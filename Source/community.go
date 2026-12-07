package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	communityMapExtension   = ".groundwork-simulator-map"
	communityPackExtension  = ".gwsmod"
	communityMapIDPrefix    = "community-map:"
	communityPackIDPrefix   = "community-placement:"
	communityWorksitePrefix = "community-worksite-"
	stockMapPath            = "assets/maps/" + railwayStockMapName
)

var (
	communitySlug     = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	windowsDeviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9¹²³]|lpt[0-9¹²³])(?:\.|$)`)
)

type communityMod struct {
	id, name, file, slug, problem string
	placements                    *communityPlacementPack
}

type communityMapFile struct {
	target, source, hash string
}

type communityMapManifest struct {
	Format        string `json:"format"`
	FormatVersion int    `json:"formatVersion"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	ContentHash   string `json:"contentHash"`
	Dimensions    struct {
		OriginX float64 `json:"originX"`
		OriginZ float64 `json:"originZ"`
		Width   float64 `json:"widthM"`
		Length  float64 `json:"lengthM"`
	} `json:"dimensions"`
}

func isCommunityModID(id string) bool {
	return strings.HasPrefix(id, communityMapIDPrefix) || strings.HasPrefix(id, communityPackIDPrefix)
}

func (launcher *Launcher) communityDirectory() string {
	return filepath.Join(filepath.Dir(launcher.settingsPath), "Community Mods")
}

func communityFileID(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, communityMapExtension):
		return communityMapIDPrefix + lower
	case strings.HasSuffix(lower, communityPackExtension):
		return communityPackIDPrefix + strings.TrimSuffix(lower, communityPackExtension)
	}
	return ""
}

func readCommunityLibrary(dir string) ([]communityMod, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var mods []communityMod
	for _, entry := range entries {
		id := communityFileID(entry.Name())
		if !entry.Type().IsRegular() || id == "" {
			continue
		}
		file := filepath.Join(dir, entry.Name())
		mod, err := readCommunityMod(file, entry.Name(), false)
		if err != nil || mod.id != id {
			if err == nil {
				err = errors.New("the package ID changed after import")
			}
			mod = communityMod{id: id, name: entry.Name(), file: file, problem: err.Error()}
		}
		mods = append(mods, mod)
	}
	sortCommunityMods(mods)
	return mods, nil
}

func sortCommunityMods(mods []communityMod) {
	slices.SortFunc(mods, func(a, b communityMod) int {
		if order := strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)); order != 0 {
			return order
		}
		return strings.Compare(a.id, b.id)
	})
}

func (launcher *Launcher) importCommunityMod(source string) (communityMod, error) {
	name := filepath.Base(source)
	if communityFileID(name) == "" {
		return communityMod{}, fmt.Errorf("choose a %s or a %s placement pack", communityMapExtension, communityPackExtension)
	}
	input, err := os.Open(source)
	if err != nil {
		return communityMod{}, err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return communityMod{}, err
	}
	if !info.Mode().IsRegular() {
		return communityMod{}, errors.New("choose a regular mod file")
	}
	dir := launcher.communityDirectory()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return communityMod{}, err
	}
	staged, err := os.CreateTemp(dir, ".import-*")
	if err != nil {
		return communityMod{}, err
	}
	defer os.Remove(staged.Name())
	_, copyErr := io.Copy(staged, input)
	if copyErr == nil {
		copyErr = staged.Sync()
	}
	closeErr := staged.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return communityMod{}, err
	}
	mod, err := readCommunityMod(staged.Name(), name, true)
	if err != nil {
		return communityMod{}, fmt.Errorf("import %s: %w", name, err)
	}

	destination := filepath.Join(dir, strings.TrimSuffix(name, filepath.Ext(name))+communityMapExtension)
	if mod.placements != nil {
		destination = filepath.Join(dir, mod.placements.ModID+communityPackExtension)
	}
	index := slices.IndexFunc(launcher.community, func(existing communityMod) bool { return existing.id == mod.id })
	if index >= 0 {
		previous := launcher.community[index]
		if mod.placements == nil && previous.problem == "" && previous.slug != mod.slug {
			return communityMod{}, fmt.Errorf("%s is already used by %s. Rename the new map file before importing it", name, previous.name)
		}
		destination = previous.file
	}
	if err := moveReplace(staged.Name(), destination); err != nil {
		return communityMod{}, err
	}
	mod.file = destination
	if index < 0 {
		launcher.community = append(launcher.community, mod)
	} else {
		launcher.community[index] = mod
	}
	sortCommunityMods(launcher.community)
	return mod, nil
}

func readCommunityMod(file, filename string, verify bool) (communityMod, error) {
	id := communityFileID(filename)
	if strings.HasPrefix(id, communityPackIDPrefix) {
		pack, err := readCommunityPlacementPack(file)
		if err != nil {
			return communityMod{}, err
		}
		return communityMod{id: communityPackIDPrefix + pack.ModID, name: pack.Name, file: file, placements: pack}, nil
	}
	if !communityMapPath("assets/maps/"+filename) || strings.HasPrefix(strings.ToLower(filename), communityWorksitePrefix) {
		return communityMod{}, errors.New("use a custom map filename without reserved names or characters")
	}
	archive, err := zip.OpenReader(file)
	if err != nil {
		return communityMod{}, fmt.Errorf("open Groundwork map: %w", err)
	}
	defer archive.Close()
	manifest, _, err := readCommunityMapManifest(&archive.Reader, verify)
	if err != nil {
		return communityMod{}, err
	}
	if manifest.Slug == "main-map-v2" || manifest.Slug == "main-map" {
		return communityMod{}, errors.New("export the custom map with its own map slug before importing")
	}
	return communityMod{id: id, name: manifest.Name, file: file, slug: manifest.Slug}, nil
}

func communityMapPath(target string) bool {
	filename, ok := strings.CutPrefix(target, "assets/maps/")
	if !ok || !strings.HasSuffix(strings.ToLower(filename), communityMapExtension) ||
		len(filename) > 180 || windowsDeviceName.MatchString(filename) ||
		strings.ContainsAny(filename, `<>:"/\|?*`) || strings.IndexFunc(filename, unicode.IsControl) >= 0 {
		return false
	}
	base := filename[:len(filename)-len(communityMapExtension)]
	if base == "" || strings.Trim(base, " .") != base {
		return false
	}
	for _, reserved := range []string{stockMapPath, "assets/maps/" + bundledTitanMapName, silverpineMapName, legacySilverpineMapName} {
		if strings.EqualFold(target, reserved) {
			return false
		}
	}
	for _, spec := range railwayMaps {
		if strings.EqualFold(target, spec.name) {
			return false
		}
	}
	for _, name := range retiredRailwayMapNames {
		if strings.EqualFold(target, name) {
			return false
		}
	}
	return true
}

func archiveMember(archive *zip.Reader, name string, limit int64) ([]byte, error) {
	var entry *zip.File
	for _, candidate := range archive.File {
		if candidate.Name != name {
			continue
		}
		if entry != nil {
			return nil, fmt.Errorf("duplicate %s", name)
		}
		entry = candidate
	}
	if entry == nil || !entry.Mode().IsRegular() || entry.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("missing or oversized %s", name)
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, fmt.Errorf("oversized %s", name)
	}
	return data, err
}

func readCommunityMapManifest(archive *zip.Reader, verify bool) (communityMapManifest, []byte, error) {
	var manifest communityMapManifest
	data, err := archiveMember(archive, "manifest.json", 64<<10)
	if err != nil {
		return manifest, nil, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, nil, fmt.Errorf("invalid map manifest: %w", err)
	}
	if manifest.Format != "groundwork-simulator-map" || manifest.FormatVersion != 1 ||
		!communitySlug.MatchString(manifest.Slug) || !communityText(manifest.Name, 120) {
		return manifest, nil, errors.New("expected a Groundwork map export with a name and a valid slug")
	}
	if verify {
		if err := verifyCommunityMapContents(archive, manifest.ContentHash); err != nil {
			return manifest, nil, err
		}
	}
	return manifest, data, nil
}

func communityText(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && len([]rune(s)) <= limit && strings.IndexFunc(s, unicode.IsControl) < 0
}

func verifyCommunityMapContents(archive *zip.Reader, expected string) error {
	const maxUncompressed = 8 << 30
	if len(archive.File) > 1024 {
		return errors.New("map archive has too many entries")
	}
	hash := sha256.New()
	var total uint64
	var project, terrain bool
	names := make(map[string]bool, len(archive.File))
	for _, entry := range archive.File {
		name := strings.TrimSuffix(entry.Name, "/")
		lower := strings.ToLower(name)
		if !filepath.IsLocal(filepath.FromSlash(name)) || path.Clean(name) != name ||
			strings.ContainsAny(name, "\\:") || names[lower] {
			return fmt.Errorf("invalid map archive entry %q", entry.Name)
		}
		names[lower] = true
		if entry.FileInfo().IsDir() {
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > maxUncompressed-total {
			return fmt.Errorf("invalid or oversized map archive entry %q", entry.Name)
		}
		total += entry.UncompressedSize64
		if name == "manifest.json" {
			continue
		}
		project = project || name == "project.json" && entry.UncompressedSize64 != 0
		terrain = terrain || name == "terrain/runtime-height.f32" && entry.UncompressedSize64 != 0
		if err := copyMapMember(hash, entry); err != nil {
			return err
		}
	}
	if !project || !terrain {
		return errors.New("map archive is missing its project or terrain")
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return errors.New("map archive content hash does not match its manifest")
	}
	return nil
}

func copyMapMember(output io.Writer, entry *zip.File) error {
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	n, err := io.Copy(output, io.LimitReader(input, int64(entry.UncompressedSize64)+1))
	if err != nil || uint64(n) != entry.UncompressedSize64 {
		return errors.Join(fmt.Errorf("invalid map archive entry %q", entry.Name), err)
	}
	return nil
}

func (install *installation) planCommunityFiles(selected []string, bundled []managedFile, owned map[string]string) ([]fileChange, error) {
	var maps []communityMapFile
	sources := map[string]communityMapFile{}
	packs := map[string][]communityMod{}
	seen := map[string]bool{}
	for _, id := range selected {
		if !isCommunityModID(id) || seen[id] {
			continue
		}
		seen[id] = true
		index := slices.IndexFunc(install.community, func(mod communityMod) bool { return mod.id == id })
		if index < 0 {
			return nil, fmt.Errorf("import the selected community mod again: %s", strings.SplitN(id, ":", 2)[1])
		}
		saved := install.community[index]
		mod, err := readCommunityMod(saved.file, filepath.Base(saved.file), true)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", saved.name, err)
		}
		if mod.id != id {
			return nil, fmt.Errorf("%s changed its mod ID. Import it again", saved.name)
		}
		if mod.placements != nil {
			packs[mod.placements.TargetMap] = append(packs[mod.placements.TargetMap], mod)
			continue
		}
		if _, exists := sources[mod.slug]; exists {
			return nil, fmt.Errorf("multiple enabled maps use the slug %s", mod.slug)
		}
		name := filepath.Base(mod.file)
		hash, err := fileDigest(mod.file)
		if err != nil {
			return nil, err
		}
		entry := communityMapFile{"assets/maps/" + name, mod.file, hash}
		sources[mod.slug] = entry
		maps = append(maps, entry)
	}
	for slug, mods := range packs {
		base := sources[slug]
		if base.source == "" {
			var err error
			base, err = install.findCommunityBaseMap(slug, selected, bundled)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", mods[0].name, err)
			}
		}
		variant, err := install.buildCommunityWorksite(base, mods)
		if err != nil {
			return nil, err
		}
		maps = append(maps, variant)
	}
	return install.planCommunityMapChanges(maps, owned)
}

func (install *installation) planCommunityMapChanges(maps []communityMapFile, owned map[string]string) ([]fileChange, error) {
	var changes []fileChange
	desired := make(map[string]bool, len(maps))
	slices.SortFunc(maps, func(a, b communityMapFile) int { return strings.Compare(a.target, b.target) })
	for _, file := range maps {
		key := strings.ToLower(file.target)
		if desired[key] {
			return nil, fmt.Errorf("multiple community mods use %s", file.target)
		}
		desired[key] = true
		target := file.target
		for previous := range owned {
			if strings.EqualFold(previous, target) {
				target = previous
				break
			}
		}
		before, err := currentHash(install.destination(target))
		if err != nil {
			return nil, err
		}
		if before != owned[target] {
			delete(owned, target)
		}
		if before == file.hash {
			continue // An identical manual copy does not become launcher owned.
		}
		if before != "" && owned[target] != before {
			return nil, fmt.Errorf("a different map already uses %s. Rename the imported map file", filepath.Base(target))
		}
		changes = append(changes, fileChange{Name: target, Before: before, After: file.hash, CommunityMap: true, source: file.source})
		owned[target] = file.hash
	}
	var removed []string
	for target := range owned {
		if !desired[strings.ToLower(target)] {
			removed = append(removed, target)
		}
	}
	slices.Sort(removed)
	for _, target := range removed {
		current, err := currentHash(install.destination(target))
		if err != nil {
			return nil, err
		}
		if current == owned[target] {
			changes = append(changes, fileChange{Name: target, Before: current, CommunityMap: true})
		}
		delete(owned, target)
	}
	return changes, nil
}
