package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	gameVersion = "0.1.4.8"
	stockHash   = "c16d7b048c2492c731de1aa2f9dfa5c05ec05dbfb58a4da1aab1987f1b050d7c"
	menuHash    = "ed4c446a5f5f693cf8eee1de0b8922fa73d0b1a2a235ea565a9927bbffc7f9d7"
	menuID      = "menu-map-selector"
	titanID     = "titan-canyon"
	silverID    = "silverpine-reach"
	railID      = "railway-shuttle"
	slotsID     = "paydirt-slots"
	coupeID     = "orange-road-coupe"
	tankerID    = "ready-set-gas-semi"
	dumpID      = "quarry-side-dump"
	hopperID    = "quarry-hopper"
)

type menuManifest struct {
	StockHash     string `json:"original_sha256"`
	PatchedHash   string `json:"patched_sha256"`
	StockSize     int64  `json:"file_size"`
	PatchedSize   int64  `json:"patched_file_size"`
	PayloadHash   string `json:"payload_sha256"`
	PayloadOffset int64  `json:"payload_offset"`
	Patches       []struct {
		Offset   int64
		Original string
		Patched  string
	}
}

type nativeManifest struct {
	GameVersion           string
	PreviousRailwaySHA256 []string
	Assets                []nativeAsset
	Variants              []nativeVariant
	LegacyVariants        []struct {
		InputSHA256  string
		OutputSHA256 string
	}
	SupportFiles []struct {
		File   string
		SHA256 string
	}
}

type nativeAsset struct {
	AssetFile   string
	AssetSHA256 string
}

type nativeVariant struct {
	Kind         string
	InputSHA256  string
	OutputSHA256 string
	InputSize    int64
	OutputSize   int64
	InsertOffset int64
	Append       string
	AppendFile   string
	AppendSHA256 string
	SoundRVA     uint32
	Changes      []struct {
		Offset int64
		Before string
		After  string
	}
	ModelParts []struct {
		AssetIndex      int
		OffsetInPayload int64
	}
}

type byteEdit struct {
	offset int64
	before []byte
	after  []byte
}

type payloadPart struct {
	size int64
	open func() (io.ReadCloser, error)
}

type binaryPatch struct {
	inputHash  string
	outputHash string
	inputSize  int64
	outputSize int64
	insertAt   int64
	edits      []byteEdit
	payload    []payloadPart
}

type managedFile struct {
	modID string
	name  string
	hash  string
	data  []byte
}

type modCatalog struct {
	patches       map[string]binaryPatch
	profiles      map[profile]string
	files         []managedFile
	olderRailway  []string
	olderTanker   map[string]string
	railMapHelper []byte
	railMapDeltas map[string][]byte
}

type profile struct {
	menu, railway, slots, coupe, tanker, dump, hopper bool
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

type modArchive struct {
	path string
	size map[string]int64
}

func openModArchive(dir, filename, expectedHash string) (modArchive, error) {
	path := filepath.Join(dir, filename)
	if err := verifyFile(path, expectedHash); err != nil {
		return modArchive{}, fmt.Errorf("open %s: %w", filename, err)
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return modArchive{}, err
	}
	defer archive.Close()
	result := modArchive{path: path, size: make(map[string]int64)}
	for _, entry := range archive.File {
		if _, duplicate := result.size[entry.Name]; duplicate {
			return modArchive{}, fmt.Errorf("duplicate %s in %s", entry.Name, filename)
		}
		result.size[entry.Name] = int64(entry.UncompressedSize64)
	}
	return result, nil
}

type archiveStream struct {
	io.ReadCloser
	archive *zip.ReadCloser
}

func (stream archiveStream) Close() error {
	err := stream.ReadCloser.Close()
	if closeErr := stream.archive.Close(); err == nil {
		return closeErr
	}
	return err
}

func (archive modArchive) open(name string) (io.ReadCloser, error) {
	handle, err := zip.OpenReader(archive.path)
	if err != nil {
		return nil, err
	}
	for _, entry := range handle.File {
		if entry.Name == name {
			stream, err := entry.Open()
			if err == nil {
				return archiveStream{stream, handle}, nil
			}
			handle.Close()
			return nil, err
		}
	}
	handle.Close()
	return nil, fmt.Errorf("%s is missing from %s", name, filepath.Base(archive.path))
}

func (archive modArchive) read(name string) ([]byte, error) {
	stream, err := archive.open(name)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	return io.ReadAll(stream)
}

func bytesPart(data []byte) payloadPart {
	return payloadPart{int64(len(data)), func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}}
}

func decodeEdit(offset int64, original, patched string) (byteEdit, error) {
	before, err := hex.DecodeString(original)
	if err != nil {
		return byteEdit{}, err
	}
	after, err := hex.DecodeString(patched)
	if err != nil {
		return byteEdit{}, err
	}
	if len(before) == 0 || len(before) != len(after) {
		return byteEdit{}, fmt.Errorf("invalid patch range at %d", offset)
	}
	return byteEdit{offset: offset, before: before, after: after}, nil
}

func openMenu(archive modArchive) (binaryPatch, error) {
	const prefix = "Groundwork_Menu_Map_Selector_v0.3.3/builds/" + gameVersion + "/"
	var manifest menuManifest
	raw, err := archive.read(prefix + "menu-patch-data.json")
	if err != nil {
		return binaryPatch{}, err
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return binaryPatch{}, err
	}
	payload, err := archive.read(prefix + "menu-payload.bin")
	if err != nil {
		return binaryPatch{}, err
	}
	if manifest.StockHash != stockHash || manifest.PatchedHash != menuHash || digest(payload) != manifest.PayloadHash {
		return binaryPatch{}, fmt.Errorf("menu patch failed the integrity check")
	}
	patch := binaryPatch{
		inputHash: stockHash, outputHash: menuHash,
		inputSize: manifest.StockSize, outputSize: manifest.PatchedSize,
		insertAt: manifest.PayloadOffset, payload: []payloadPart{bytesPart(payload)},
	}
	for _, item := range manifest.Patches {
		edit, err := decodeEdit(item.Offset, item.Original, item.Patched)
		if err != nil {
			return binaryPatch{}, err
		}
		patch.edits = append(patch.edits, edit)
	}
	return patch, nil
}

func readNative(archive modArchive, name string) (nativeManifest, error) {
	raw, err := archive.read(name)
	if err != nil {
		return nativeManifest{}, err
	}
	var manifest nativeManifest
	err = json.Unmarshal(raw, &manifest)
	return manifest, err
}

func nativePatchLayout(variant nativeVariant) (binaryPatch, error) {
	patch := binaryPatch{
		inputHash: variant.InputSHA256, outputHash: variant.OutputSHA256,
		inputSize: variant.InputSize, outputSize: variant.OutputSize, insertAt: variant.InsertOffset,
	}
	if patch.insertAt == 0 {
		patch.insertAt = patch.inputSize
	}
	for _, item := range variant.Changes {
		edit, err := decodeEdit(item.Offset, item.Before, item.After)
		if err != nil {
			return binaryPatch{}, err
		}
		patch.edits = append(patch.edits, edit)
	}
	return patch, nil
}

func makeNativePatch(manifest nativeManifest, variant nativeVariant, archives []modArchive) (binaryPatch, error) {
	patch, err := nativePatchLayout(variant)
	if err != nil {
		return binaryPatch{}, err
	}
	base, err := hex.DecodeString(variant.Append)
	if err != nil {
		return binaryPatch{}, err
	}
	if variant.AppendFile != "" {
		base, err = archives[0].read(variant.AppendFile)
		if err != nil {
			return binaryPatch{}, err
		}
		if digest(base) != variant.AppendSHA256 {
			return binaryPatch{}, fmt.Errorf("%s failed the integrity check", variant.AppendFile)
		}
	}
	var insertionSize int64
	basePos := int64(0)
	parts := slices.Clone(variant.ModelParts)
	slices.SortFunc(parts, func(a, b struct {
		AssetIndex      int
		OffsetInPayload int64
	}) int {
		if a.OffsetInPayload < b.OffsetInPayload {
			return -1
		}
		if a.OffsetInPayload > b.OffsetInPayload {
			return 1
		}
		return 0
	})
	for _, part := range parts {
		count := part.OffsetInPayload - insertionSize
		if count < 0 || count > int64(len(base))-basePos || part.AssetIndex < 0 || part.AssetIndex >= len(manifest.Assets) {
			return binaryPatch{}, fmt.Errorf("invalid native asset position")
		}
		patch.payload = append(patch.payload, bytesPart(base[basePos:basePos+count]))
		basePos += count
		asset, err := assetPart(manifest.Assets[part.AssetIndex], archives)
		if err != nil {
			return binaryPatch{}, err
		}
		patch.payload = append(patch.payload, asset)
		insertionSize = part.OffsetInPayload + asset.size
	}
	patch.payload = append(patch.payload, bytesPart(base[basePos:]))
	return patch, nil
}

func assetPart(asset nativeAsset, archives []modArchive) (payloadPart, error) {
	for _, archive := range archives {
		if size := archive.size[asset.AssetFile]; size > 0 {
			return payloadPart{size, func() (io.ReadCloser, error) {
				return archive.open(asset.AssetFile)
			}}, nil
		}
	}
	return payloadPart{}, fmt.Errorf("native asset %s is missing", asset.AssetFile)
}

func addSupportFiles(archive modArchive, manifest nativeManifest, modID, dir string) ([]managedFile, error) {
	var files []managedFile
	for _, item := range manifest.SupportFiles {
		data, err := archive.read(item.File)
		if err != nil {
			return nil, err
		}
		if digest(data) != item.SHA256 || !filepath.IsLocal(filepath.FromSlash(item.File)) {
			return nil, fmt.Errorf("companion file %s failed the integrity check", item.File)
		}
		files = append(files, managedFile{modID, dir + "/" + item.File, item.SHA256, data})
	}
	return files, nil
}

func (catalog modCatalog) addProfiles(manifest nativeManifest, archives []modArchive, key profile) error {
	found := false
	for _, variant := range manifest.Variants {
		if variant.InputSHA256 != stockHash && variant.InputSHA256 != menuHash {
			continue
		}
		found = true
		patch, err := makeNativePatch(manifest, variant, archives)
		if err != nil {
			return err
		}
		// Railway includes the map selector in both published patch variants.
		key.menu = key.railway || patch.inputHash == menuHash
		catalog.profiles[key] = patch.outputHash
		if _, exists := catalog.patches[patch.outputHash]; !exists {
			catalog.patches[patch.outputHash] = patch
		}
	}
	if !found {
		return fmt.Errorf("mod package has no executable variant for Groundwork Simulator %s", gameVersion)
	}
	return nil
}

func openCatalog(dir string) (modCatalog, error) {
	const menuChecksum = "5a4e72c72620a257d1a6e5905aa158bef5f96b5a9118d8f029807aa9e8dec9a2"
	const railChecksum = "6a56a93e7ac718dc9d756af8349de81a3d675b71c521caa4e98e7af410640f63"
	const slotsChecksum = "708746271d7af389b22cdee08e97de1749c881146a1b7debf70857944d72d05b"
	const coupeChecksum = "354a41357bc96d8965aa1dabca36fe522df1a19f4e88850803769ad7db4b734c"
	const tankerChecksum = "f9b65955316dbb87cfd24db7b8c6c84c4d459ea5a5c0dfda0f240eafe4c1015b"
	menuArchive, err := openModArchive(dir, "menu.zip", menuChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	rail, err := openModArchive(dir, "railway.zip", railChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	slots, err := openModArchive(dir, "paydirt.zip", slotsChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	coupe, err := openModArchive(dir, "coupe.zip", coupeChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	tanker, err := openModArchive(dir, "tanker.zip", tankerChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	dump, err := openModArchive(dir, "sidedump.zip", sideDumpChecksum)
	if err != nil {
		return modCatalog{}, err
	}

	menu, err := openMenu(menuArchive)
	if err != nil {
		return modCatalog{}, err
	}
	catalog := modCatalog{
		patches:  map[string]binaryPatch{menuHash: menu},
		profiles: map[profile]string{{}: stockHash, {menu: true}: menuHash},
	}
	railManifest, err := readNative(rail, "Rail_Patch_Data.json")
	if err != nil {
		return modCatalog{}, err
	}
	catalog.olderRailway = railManifest.PreviousRailwaySHA256
	if err := catalog.addProfiles(railManifest, []modArchive{rail}, profile{railway: true}); err != nil {
		return modCatalog{}, err
	}

	slotsManifest, err := readNative(slots, "Paydirt_Patch_Data.json")
	if err != nil {
		return modCatalog{}, err
	}
	if err := catalog.addProfiles(slotsManifest, []modArchive{slots}, profile{slots: true}); err != nil {
		return modCatalog{}, err
	}
	slotsFiles, err := addSupportFiles(slots, slotsManifest, slotsID, "Paydirt_Slots")
	if err != nil {
		return modCatalog{}, err
	}
	catalog.files = append(catalog.files, slotsFiles...)

	coupeManifest, err := readNative(coupe, "Campaign_Patch_Data.json")
	if err != nil {
		return modCatalog{}, err
	}
	if err := catalog.addProfiles(coupeManifest, []modArchive{coupe}, profile{coupe: true}); err != nil {
		return modCatalog{}, err
	}
	coupeFiles, err := addSupportFiles(coupe, coupeManifest, coupeID, "Orange_Road_Coupe")
	if err != nil {
		return modCatalog{}, err
	}
	catalog.files = append(catalog.files, coupeFiles...)

	tankerManifest, err := readNative(tanker, "Ready_Set_Gas_Patch.json")
	if err != nil {
		return modCatalog{}, err
	}
	if err := catalog.addProfiles(tankerManifest, []modArchive{tanker}, profile{tanker: true}); err != nil {
		return modCatalog{}, err
	}
	catalog.olderTanker = make(map[string]string, len(tankerManifest.LegacyVariants))
	for _, variant := range tankerManifest.LegacyVariants {
		if variant.InputSHA256 != stockHash && variant.InputSHA256 != menuHash {
			continue
		}
		if variant.OutputSHA256 == "" ||
			!validDigestOrEmpty(variant.OutputSHA256) || catalog.knows(variant.OutputSHA256) {
			return modCatalog{}, fmt.Errorf("unexpected previous Ready-Set-Gas executable %s", variant.OutputSHA256)
		}
		catalog.olderTanker[variant.OutputSHA256] = variant.InputSHA256
	}

	dumpManifest, err := readNative(dump, "Quarry_Side_Dump_Patch.json")
	if err != nil {
		return modCatalog{}, err
	}
	if err := catalog.addProfiles(dumpManifest, []modArchive{dump}, profile{dump: true}); err != nil {
		return modCatalog{}, err
	}
	hopper, err := openModArchive(dir, "hopper.zip", hopperChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	// Register the original Side Dump recipe before selecting the current
	// trailer recipes so existing game files can be restored without a backup.
	for _, item := range []compatibilityFile{
		{"Quarry_Hopper_Patch.json", profile{hopper: true}},
		{"Quarry_Side_Dump_Factory_Patch.json", profile{dump: true}},
		{"Quarry_Both_Trailers_Patch.json", profile{dump: true, hopper: true}},
	} {
		manifest, err := readNative(hopper, item.file)
		if err != nil {
			return modCatalog{}, err
		}
		if err := catalog.addProfiles(manifest, []modArchive{hopper}, item.key); err != nil {
			return modCatalog{}, err
		}
	}
	if err := catalog.openCombinations(dir, []modArchive{rail, slots, coupe, tanker, dump}); err != nil {
		return modCatalog{}, err
	}
	railParents := catalog.railwayProfileKeys()
	quarry, err := openModArchive(dir, "quarry-combinations.zip", quarryCombinationsChecksum)
	if err != nil {
		return modCatalog{}, err
	}
	// Updated Quarry models come from hopper.zip. The public sidedump.zip
	// remains the model source for restoring earlier combinations.
	if err := catalog.openQuarryCombinations(quarry, []modArchive{quarry, hopper, rail, slots, coupe, tanker}); err != nil {
		return modCatalog{}, err
	}
	if err := catalog.openRailwayAudio(dir, rail, quarry, railParents); err != nil {
		return modCatalog{}, err
	}
	if err := catalog.registerPreviousLauncher(); err != nil {
		return modCatalog{}, err
	}
	if err := catalog.registerQuarryRecovery(); err != nil {
		return modCatalog{}, err
	}
	const titanMapName = "Titan_Canyon_v0.36.groundwork-simulator-map"
	const titanMapHash = "ced290746976b1aab6e77ba6029340a7438fa64a34779a8350685368c41d0bed"
	titanMap, err := os.ReadFile(filepath.Join(dir, titanMapName))
	if err != nil {
		return modCatalog{}, err
	}
	catalog.files = append(catalog.files, managedFile{titanID, "assets/maps/" + titanMapName, titanMapHash, titanMap})
	railMaps := []struct{ name, hash string }{
		{"Flat_Railway_No_17_Freight.groundwork-simulator-map", "9978c1cce529f2ea735de74e255706dd542987495e7adb68753d1439b97ee827"},
		{"Flat_Railway_No_17_Freight_Quarry_Track.groundwork-simulator-map", "ccaa5fd888afb4354a50456a99ed64133a26506bd63eee894e3db8ff019777d6"},
	}
	for _, item := range railMaps {
		data, err := rail.read(item.name)
		if err != nil {
			return modCatalog{}, err
		}
		catalog.files = append(catalog.files, managedFile{railID, "assets/maps/" + item.name, item.hash, data})
	}
	for _, entry := range catalog.files {
		if digest(entry.data) != entry.hash {
			return modCatalog{}, fmt.Errorf("%s failed the integrity check", entry.name)
		}
	}
	catalog.railMapHelper, err = rail.read("Main_Railway_Map.exe")
	if err != nil {
		return modCatalog{}, err
	}
	catalog.railMapDeltas = make(map[string][]byte)
	for _, revision := range railwayMapRevisions {
		data, err := rail.read(revision.deltaName)
		if err != nil {
			return modCatalog{}, err
		}
		if digest(data) != revision.deltaHash {
			return modCatalog{}, fmt.Errorf("the Railway Shuttle map delta failed verification: %s", revision.deltaName)
		}
		catalog.railMapDeltas[revision.stockHash] = data
	}
	return catalog, nil
}

type compatibilityFile struct {
	file string
	key  profile
}

func (catalog modCatalog) openCombinations(dir string, archives []modArchive) error {
	combinations := []compatibilityFile{
		{"rail-slots.json", profile{railway: true, slots: true}},
		{"rail-coupe.json", profile{railway: true, coupe: true}},
		{"slots-coupe.json", profile{slots: true, coupe: true}},
		{"rail-slots-coupe.json", profile{railway: true, slots: true, coupe: true}},
		{"rail-tanker.json", profile{railway: true, tanker: true}},
		{"slots-tanker.json", profile{slots: true, tanker: true}},
		{"coupe-tanker.json", profile{coupe: true, tanker: true}},
		{"rail-slots-tanker.json", profile{railway: true, slots: true, tanker: true}},
		{"rail-coupe-tanker.json", profile{railway: true, coupe: true, tanker: true}},
		{"slots-coupe-tanker.json", profile{slots: true, coupe: true, tanker: true}},
		{"rail-slots-coupe-tanker.json", profile{railway: true, slots: true, coupe: true, tanker: true}},
	}
	combinations = append(combinations, combinationsForTrailer("dump", profile{dump: true})...)
	for _, combo := range combinations {
		path := filepath.Join(dir, "Compatibility", combo.file)
		expected := combinationChecksums[combo.file]
		if combo.key.dump {
			expected = dumpCombinationChecksums[combo.file]
		}
		if err := verifyFile(path, expected); err != nil {
			return fmt.Errorf("verify %s: %w", combo.file, err)
		}
		var manifest nativeManifest
		if err := readJSON(path, &manifest); err != nil {
			return err
		}
		if err := catalog.addProfiles(manifest, archives, combo.key); err != nil {
			return err
		}
	}
	return nil
}

func combinationsForTrailer(trailer string, selected profile) []compatibilityFile {
	const railFlag, slotsFlag, coupeFlag, tankerFlag = 1, 2, 4, 8
	names := [...]string{"rail", "slots", "coupe", "tanker"}
	combinations := make([]compatibilityFile, 0, 15)
	for flags := 1; flags < 1<<len(names); flags++ {
		var parts []string
		for bit, name := range names {
			if flags&(1<<bit) != 0 {
				parts = append(parts, name)
			}
		}
		key := selected
		key.railway = flags&railFlag != 0
		key.slots = flags&slotsFlag != 0
		key.coupe = flags&coupeFlag != 0
		key.tanker = flags&tankerFlag != 0
		name := strings.Join(append(parts, trailer), "-") + ".json"
		combinations = append(combinations, compatibilityFile{name, key})
	}
	return combinations
}

func (catalog modCatalog) knows(hash string) bool {
	_, known := catalog.patches[hash]
	return hash == stockHash || known || slices.Contains(catalog.olderRailway, hash) || catalog.olderTanker[hash] != ""
}

func (patch binaryPatch) payloadSize() int64 {
	var n int64
	for _, part := range patch.payload {
		n += part.size
	}
	return n
}

func (part payloadPart) copyTo(output io.Writer) error {
	if part.size == 0 {
		return nil
	}
	stream, err := part.open()
	if err != nil {
		return err
	}
	defer stream.Close()
	n, err := io.Copy(output, stream)
	if err != nil {
		return err
	}
	if n != part.size {
		return fmt.Errorf("unexpected patch payload size")
	}
	return nil
}

// transform creates a verified executable variant from a verified input copy.
func (patch binaryPatch) transform(source, destination string, reverse bool) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	size, expectedHash := patch.inputSize, patch.outputHash
	if reverse {
		size, expectedHash = patch.outputSize, patch.inputHash
	}
	payloadSize := patch.outputSize - patch.inputSize
	if info.Size() != size || patch.insertAt < 0 || patch.insertAt > patch.inputSize ||
		payloadSize < 0 || (!reverse && patch.payloadSize() != payloadSize) {
		return fmt.Errorf("unexpected executable size")
	}
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer output.Close()
	if _, err := io.CopyN(output, input, patch.insertAt); err != nil {
		return err
	}
	if reverse {
		if _, err := input.Seek(payloadSize, io.SeekCurrent); err != nil {
			return err
		}
	} else {
		for _, part := range patch.payload {
			if err := part.copyTo(output); err != nil {
				return err
			}
		}
	}
	if _, err := io.Copy(output, input); err != nil {
		return err
	}
	for _, edit := range patch.edits {
		before, after := edit.before, edit.after
		if reverse {
			before, after = after, before
		}
		if edit.offset < 0 || edit.offset+int64(len(before)) > patch.insertAt {
			return fmt.Errorf("executable edit crosses the patch boundary")
		}
		current := make([]byte, len(before))
		if _, err := input.ReadAt(current, edit.offset); err != nil {
			return err
		}
		if !bytes.Equal(current, before) {
			return fmt.Errorf("unexpected executable bytes at offset %d", edit.offset)
		}
		if _, err := output.WriteAt(after, edit.offset); err != nil {
			return err
		}
	}
	if err := output.Sync(); err != nil {
		return err
	}
	if err := output.Close(); err != nil {
		return err
	}
	return verifyFile(destination, expectedHash)
}

func (catalog modCatalog) profileFor(selected []string) (profile, error) {
	key := profile{
		menu:    slices.Contains(selected, menuID) || slices.Contains(selected, titanID),
		railway: slices.Contains(selected, railID),
		slots:   slices.Contains(selected, slotsID),
		coupe:   slices.Contains(selected, coupeID),
		tanker:  slices.Contains(selected, tankerID),
		dump:    slices.Contains(selected, dumpID),
		hopper:  slices.Contains(selected, hopperID),
	}
	key.menu = key.menu || key.railway
	if _, exists := catalog.profiles[key]; !exists && key.slots && key.coupe {
		key.menu = true
	}
	if _, exists := catalog.profiles[key]; !exists {
		return profile{}, fmt.Errorf("this mod combination is unavailable for the game build")
	}
	return key, nil
}

func (catalog modCatalog) realize(source, destination, desired string) error {
	if desired == stockHash {
		return copyFile(source, destination)
	}
	patch, exists := catalog.patches[desired]
	if !exists {
		return fmt.Errorf("cannot construct executable variant %.12s", desired)
	}
	if patch.inputHash == stockHash {
		return patch.transform(source, destination, false)
	}
	intermediate := destination + ".base"
	defer os.Remove(intermediate)
	if err := catalog.realize(source, intermediate, patch.inputHash); err != nil {
		return err
	}
	return patch.transform(intermediate, destination, false)
}

func (catalog modCatalog) restoreStock(source, destination, active string) error {
	if active == stockHash {
		return copyFile(source, destination)
	}
	patch, exists := catalog.patches[active]
	if !exists {
		return fmt.Errorf("restore the previous mod build with its original launcher or installer before switching profiles")
	}
	if patch.inputHash == stockHash {
		return patch.transform(source, destination, true)
	}
	intermediate := destination + ".base-" + active[:12]
	defer os.Remove(intermediate)
	if err := patch.transform(source, intermediate, true); err != nil {
		return err
	}
	return catalog.restoreStock(intermediate, destination, patch.inputHash)
}

func isSafeManagedPath(path string) bool {
	return path == "game.exe" || (!strings.Contains(path, `\`) && filepath.IsLocal(filepath.FromSlash(path)))
}
