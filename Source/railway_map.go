package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The Windows implementation hides the builder console. Tests substitute the
// same builder compiled for the host; release execution always uses the pinned
// bundled Windows helper.
var railwayMapCommandForBuild func(context.Context, string, string, string) *exec.Cmd = railwayMapCommand

const (
	railwayMainMapName   = "assets/maps/main-map-perimeter-railway-loading-stops.groundwork-simulator-map"
	railwayStockMapName  = "main-map.groundwork-simulator-map"
	railwayMapHelperName = "Main_Railway_Map.exe"
	railwayMapHelperHash = "008eb349414d82fd33630f19aa777dd9ef0529b8588e9af8979cb0a99d70b867"
)

type railwayMapRevision struct {
	stockHash, deltaName, deltaHash, archiveHash, contentHash, metaHash string
	manifestSize, projectSize                                           uint64
}

// Exact known surveys share their map identity. Existing recognized output is
// retained before consulting the current stock revision, preserving old saves.
var railwayMapRevisions = [...]railwayMapRevision{
	{
		stockHash:    "3e19701655bd26f81b9f7c8634b12ba7d71ca3de34fc8f107189cb5f4c7fad42",
		deltaName:    "Main_Perimeter_Loading_Stops_Map_Delta.json",
		deltaHash:    "64a1dcbfa2bf99fe9408ea4784d644401d80184c51af5fe2a7e250e0af82d5b9",
		archiveHash:  "8c1617cbc55943074f2af4198811170d5f8dab97e511cceea49bd3060119e20d",
		contentHash:  "c8821c38bfce2288ee6a42045e1b4a2ab0815fc3590c67687c262c784abc6d52",
		metaHash:     "096ada1a6e30f802ac54a610af2b2a06880394bfbf6f617af7cef4a265682b6d",
		manifestSize: 1575,
		projectSize:  16691208,
	},
	{
		stockHash:    "7b6952967f08c51c56c0557e05d6a7e257ba46c9bb01a7f9f6953dc638660b1d",
		deltaName:    "Map_Deltas/7b6952967f08/Main_Perimeter_Loading_Stops_Map_Delta.json",
		deltaHash:    "a23091b0d7af8166053ca6ecc8b0c786a570cc8a0348be5cbb31898a5988bfcc",
		archiveHash:  "3ab839a6e69aa38cf8b74ee3c250285e473394c62f8f155b0e0ece62b6af7137",
		contentHash:  "150c99191cd1bff2c3aa12e4a77dd03055d0ad057db9fc72f53ca21008554538",
		metaHash:     "fcb1e54202d8f8166a523ba7402b4a8faaddab1ecbc25150c9993e999441a384",
		manifestSize: 1603,
		projectSize:  16691532,
	},
}

func railwayRevisionForStock(hash string) *railwayMapRevision {
	for i := range railwayMapRevisions {
		if railwayMapRevisions[i].stockHash == hash {
			return &railwayMapRevisions[i]
		}
	}
	return nil
}

func knownRailwayArchive(hash string) bool {
	for _, revision := range railwayMapRevisions {
		if revision.archiveHash == hash {
			return true
		}
	}
	return false
}

// Railway Main Map generation uses a temporary copy of the local stock map.
// The caller commits only the verified output with the other managed files.
func (catalog modCatalog) railwayMainMap(root string) (managedFile, error) {
	destination := filepath.Join(root, filepath.FromSlash(railwayMainMapName))
	active, err := railwayMapHash(destination)
	if err != nil {
		return managedFile{}, err
	}
	if active != "" {
		return loadRailwayMainMap(destination)
	}
	source := filepath.Join(filepath.Dir(destination), railwayStockMapName)
	sourceHash, err := currentHash(source)
	if err != nil {
		return managedFile{}, err
	}
	revision := railwayRevisionForStock(sourceHash)
	if revision == nil {
		// The two bundled quarry maps are available independently of this overlay.
		return managedFile{}, nil
	}
	mapDelta := catalog.railMapDeltas[sourceHash]
	if digest(catalog.railMapHelper) != railwayMapHelperHash || digest(mapDelta) != revision.deltaHash {
		return managedFile{}, errors.New("the Railway Shuttle map builder or delta failed verification")
	}

	stage, err := os.MkdirTemp("", "groundwork-railway-")
	if err != nil {
		return managedFile{}, err
	}
	defer os.RemoveAll(stage)
	maps := filepath.Join(stage, "maps")
	if err := os.Mkdir(maps, 0700); err != nil {
		return managedFile{}, err
	}
	if err := copyFile(source, filepath.Join(maps, railwayStockMapName)); err != nil {
		return managedFile{}, err
	}
	helper := filepath.Join(stage, railwayMapHelperName)
	if err := os.WriteFile(helper, catalog.railMapHelper, 0700); err != nil {
		return managedFile{}, err
	}
	delta := filepath.Join(stage, "route-delta.json")
	if err := os.WriteFile(delta, mapDelta, 0600); err != nil {
		return managedFile{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := railwayMapCommandForBuild(ctx, helper, maps, delta)
	cmd.Dir = stage
	if text, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return managedFile{}, fmt.Errorf("building the railway map timed out: %w", ctx.Err())
		}
		return managedFile{}, fmt.Errorf("building the railway map failed: %w (%s)", err, strings.TrimSpace(string(text)))
	}
	return loadRailwayMainMapForRevision(filepath.Join(maps, filepath.Base(destination)), revision)
}

func loadRailwayMainMap(path string) (managedFile, error) {
	return loadRailwayMainMapForRevision(path, nil)
}

func loadRailwayMainMapForRevision(path string, revision *railwayMapRevision) (managedFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return managedFile{}, err
	}
	hash := digest(data)
	if (revision != nil && hash != revision.archiveHash) || (revision == nil && !knownRailwayArchive(hash)) {
		if err := verifyRailwayMainMapRevision(bytes.NewReader(data), int64(len(data)), revision); err != nil {
			return managedFile{}, fmt.Errorf("railway loading stops map failed verification: %w", err)
		}
	}
	return managedFile{modID: railID, name: railwayMainMapName, hash: hash, data: data}, nil
}

// railwayMapHash recognizes a previously generated map without requiring the
// stock map to still exist. It preserves same-name maps with different content.
func railwayMapHash(path string) (string, error) {
	hash, err := currentHash(path)
	if err != nil || hash == "" || knownRailwayArchive(hash) {
		return hash, err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if err := verifyRailwayMainMap(file, info.Size()); err != nil {
		return "", fmt.Errorf("a different file already occupies %s: %w", path, err)
	}
	return hash, nil
}

func verifyRailwayMainMap(reader io.ReaderAt, size int64) error {
	return verifyRailwayMainMapRevision(reader, size, nil)
}

func verifyRailwayMainMapRevision(reader io.ReaderAt, size int64, revision *railwayMapRevision) error {
	archive, err := zip.NewReader(reader, size)
	if err != nil {
		return err
	}
	// Name, order and size checks make the digest independent of ZIP compressor
	// metadata while preserving each member's boundary and identity.
	members := [...]struct {
		name string
		size uint64
	}{
		{"manifest.json", 0},
		{"project.json", 0},
		{"terrain/base-height.f32", 2364420},
		{"terrain/base-surface.u8", 591105},
		{"terrain/base-grass.u8", 591105},
		{"terrain/runtime-height.f32", 2364420},
		{"terrain/runtime-surface.u8", 591105},
		{"terrain/runtime-grass.u8", 591105},
		{"terrain/protected.u8", 591105},
		{"terrain/water-depth.f32", 2364420},
		{"terrain/water-velocity-x.f32", 2364420},
		{"terrain/water-velocity-z.f32", 2364420},
		{"terrain/gold-richness.u8", 591105},
		{"terrain/gold-depth.u8", 591105},
		{"terrain/gold-thickness.u8", 591105},
		{"terrain/gold-depth-high.u8", 591105},
		{"terrain/material-surface.u8", 9433088},
		{"thumbnail.webp", 207164},
	}
	if len(archive.File) != len(members) {
		return errors.New("unexpected railway map member count")
	}
	// Select one complete pinned result from its manifest, then enforce that
	// revision's project size and content digest. Results cannot be mixed.
	meta := archive.File[0]
	if meta.Name != "manifest.json" || meta.UncompressedSize64 > 4096 {
		return errors.New("unexpected railway map manifest")
	}
	stream, err := meta.Open()
	if err != nil {
		return err
	}
	metaData, err := io.ReadAll(io.LimitReader(stream, 4097))
	stream.Close()
	if err != nil {
		return err
	}
	metaHash := digest(metaData)
	if revision == nil {
		for i := range railwayMapRevisions {
			if railwayMapRevisions[i].metaHash == metaHash {
				revision = &railwayMapRevisions[i]
				break
			}
		}
	}
	if revision == nil || metaHash != revision.metaHash || uint64(len(metaData)) != revision.manifestSize {
		return errors.New("railway map manifest failed verification")
	}
	members[0].size, members[1].size = revision.manifestSize, revision.projectSize
	content := sha256.New()
	for i, member := range archive.File {
		expected := members[i]
		if member.Name != expected.name || member.UncompressedSize64 != expected.size {
			return fmt.Errorf("unexpected railway map member %s", member.Name)
		}
		if i == 0 {
			continue
		}
		stream, err := member.Open()
		if err != nil {
			return err
		}
		n, copyErr := io.Copy(content, io.LimitReader(stream, int64(expected.size)+1))
		stream.Close()
		if copyErr != nil {
			return copyErr
		}
		if n != int64(expected.size) {
			return fmt.Errorf("unexpected size for railway map member %s", member.Name)
		}
	}
	if hex.EncodeToString(content.Sum(nil)) != revision.contentHash {
		return errors.New("railway map content failed verification")
	}
	return nil
}
