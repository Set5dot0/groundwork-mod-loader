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
	"sort"
	"strings"
)

const (
	stockHash = "2651a16bac519ed5c8d9838aec82a4d8dc225f092bdadbe17349aa9702e9975d"
	menuHash  = "a38bdcc1677db822acac7c1df755462deae5b0e696f056eb261fd738465b6a2b"
	railHash  = "6a1702f46e782799322a13e6716102a029e9c08f7eb5fc745aab44d99b224e97"
	menuID    = "menu-map-selector"
	titanID   = "titan-canyon"
	railID    = "railway-shuttle"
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

type railwayManifest struct {
	Assets []struct {
		AssetFile   string
		AssetSHA256 string
	}
	Variants []struct {
		Kind         string
		InputSHA256  string
		OutputSHA256 string
		InputSize    int64
		OutputSize   int64
		InsertOffset int64
		Append       string
		Changes      []struct {
			Offset int64
			Before string
			After  string
		}
		ModelParts []struct {
			AssetIndex      int
			OffsetInPayload int
		}
	}
}

type byteEdit struct {
	offset int64
	before []byte
	after  []byte
}

type binaryPatch struct {
	inputHash  string
	outputHash string
	inputSize  int64
	outputSize int64
	insertAt   int64
	edits      []byteEdit
	payload    []byte
}

type mapPackage struct {
	modID string
	name  string
	hash  string
	data  []byte
}

type modCatalog struct {
	menu    binaryPatch
	railway binaryPatch
	maps    []mapPackage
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

func readArchive(path, expectedHash string, wanted func(string) bool) (map[string][]byte, error) {
	pack, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer pack.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, pack)
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(hash.Sum(nil)) != expectedHash {
		return nil, fmt.Errorf("%s failed the integrity check", filepath.Base(path))
	}
	archive, err := zip.NewReader(pack, size)
	if err != nil {
		return nil, err
	}
	entries := make(map[string][]byte)
	for _, file := range archive.File {
		if !wanted(file.Name) {
			continue
		}
		stream, err := file.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			return nil, err
		}
		entries[file.Name] = data
	}
	return entries, nil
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

const menuPrefix = "Groundwork_Menu_Map_Selector_v0.3.2/builds/0.1.4.7/"

func openMenu(entries map[string][]byte) (binaryPatch, error) {
	var manifest menuManifest
	if err := json.Unmarshal(entries[menuPrefix+"menu-patch-data.json"], &manifest); err != nil {
		return binaryPatch{}, err
	}
	payload := entries[menuPrefix+"menu-payload.bin"]
	if manifest.StockHash != stockHash || manifest.PatchedHash != menuHash || digest(payload) != manifest.PayloadHash {
		return binaryPatch{}, fmt.Errorf("menu patch failed the integrity check")
	}
	patch := binaryPatch{
		inputHash: stockHash, outputHash: menuHash,
		inputSize: manifest.StockSize, outputSize: manifest.PatchedSize,
		insertAt: manifest.PayloadOffset, payload: payload,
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

func openRailway(entries map[string][]byte) (binaryPatch, error) {
	var manifest railwayManifest
	if err := json.Unmarshal(entries["Rail_Patch_Data.json"], &manifest); err != nil {
		return binaryPatch{}, err
	}
	for _, variant := range manifest.Variants {
		if variant.Kind != "original" || variant.InputSHA256 != stockHash || variant.OutputSHA256 != railHash {
			continue
		}
		base, err := hex.DecodeString(variant.Append)
		if err != nil {
			return binaryPatch{}, err
		}
		var payload bytes.Buffer
		sort.Slice(variant.ModelParts, func(i, j int) bool {
			return variant.ModelParts[i].OffsetInPayload < variant.ModelParts[j].OffsetInPayload
		})
		basePos := 0
		for _, part := range variant.ModelParts {
			count := part.OffsetInPayload - payload.Len()
			if count < 0 || count > len(base)-basePos || part.AssetIndex < 0 || part.AssetIndex >= len(manifest.Assets) {
				return binaryPatch{}, fmt.Errorf("invalid railway model position")
			}
			asset := manifest.Assets[part.AssetIndex]
			model := entries[asset.AssetFile]
			if len(model) == 0 || digest(model) != asset.AssetSHA256 {
				return binaryPatch{}, fmt.Errorf("railway model failed the integrity check: %s", asset.AssetFile)
			}
			payload.Write(base[basePos : basePos+count])
			basePos += count
			payload.Write(model)
		}
		payload.Write(base[basePos:])
		patch := binaryPatch{
			inputHash: stockHash, outputHash: railHash,
			inputSize: variant.InputSize, outputSize: variant.OutputSize,
			insertAt: variant.InsertOffset, payload: payload.Bytes(),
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
	return binaryPatch{}, fmt.Errorf("railway patch does not match Groundwork Simulator 0.1.4.7")
}

func openCatalog(dir string) (modCatalog, error) {
	const menuArchiveHash = "7e6d50be1cb77b706d25a9aafa64bbc92a16eeb31c8914591dd0978f242eccc0"
	const railArchiveHash = "7db7bcf3effa64b6e68390c74cf35363c6127d7c2769ace977ffc0c7f89ac75a"
	const freight = "Flat_Railway_No_17_Freight.groundwork-simulator-map"
	const quarry = "Flat_Railway_No_17_Freight_Quarry_Track.groundwork-simulator-map"
	menuEntries, err := readArchive(filepath.Join(dir, "menu.zip"), menuArchiveHash, func(name string) bool {
		return name == menuPrefix+"menu-patch-data.json" || name == menuPrefix+"menu-payload.bin"
	})
	if err != nil {
		return modCatalog{}, fmt.Errorf("open Menu Map Selector: %w", err)
	}
	menu, err := openMenu(menuEntries)
	if err != nil {
		return modCatalog{}, err
	}
	railEntries, err := readArchive(filepath.Join(dir, "railway.zip"), railArchiveHash, func(name string) bool {
		return name == "Rail_Patch_Data.json" || name == freight || name == quarry || strings.HasSuffix(name, ".glb")
	})
	if err != nil {
		return modCatalog{}, fmt.Errorf("open Railway Shuttle: %w", err)
	}
	rail, err := openRailway(railEntries)
	if err != nil {
		return modCatalog{}, err
	}
	titanName := "Titan_Canyon_v0.36.groundwork-simulator-map"
	titanData, err := os.ReadFile(filepath.Join(dir, titanName))
	if err != nil {
		return modCatalog{}, fmt.Errorf("open Titan Canyon: %w", err)
	}
	maps := []mapPackage{
		{titanID, titanName, "ced290746976b1aab6e77ba6029340a7438fa64a34779a8350685368c41d0bed", titanData},
		{railID, freight, "9978c1cce529f2ea735de74e255706dd542987495e7adb68753d1439b97ee827", railEntries[freight]},
		{railID, quarry, "ccaa5fd888afb4354a50456a99ed64133a26506bd63eee894e3db8ff019777d6", railEntries[quarry]},
	}
	for _, entry := range maps {
		if digest(entry.data) != entry.hash {
			return modCatalog{}, fmt.Errorf("map failed the integrity check: %s", entry.name)
		}
	}
	return modCatalog{menu: menu, railway: rail, maps: maps}, nil
}

// transform writes an exact executable variant without changing the input.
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
	payloadSize := int64(len(patch.payload))
	if info.Size() != size || patch.insertAt < 0 || patch.insertAt > patch.inputSize ||
		patch.inputSize+payloadSize != patch.outputSize {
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
		inserted := make([]byte, len(patch.payload))
		if _, err := io.ReadFull(input, inserted); err != nil {
			return err
		}
		if !bytes.Equal(inserted, patch.payload) {
			return fmt.Errorf("unexpected executable patch payload")
		}
	} else if _, err := output.Write(patch.payload); err != nil {
		return err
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
	actual, err := fileDigest(destination)
	if err != nil {
		return err
	}
	if actual != expectedHash {
		return fmt.Errorf("rebuilt executable failed the integrity check")
	}
	return nil
}
