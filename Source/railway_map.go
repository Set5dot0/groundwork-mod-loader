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
	"path/filepath"
	"strings"
	"time"
)

const (
	railwayMainMapName        = "assets/maps/main-map-perimeter-railway-loading-stops.groundwork-simulator-map"
	railwayMainMapArchiveHash = "8c1617cbc55943074f2af4198811170d5f8dab97e511cceea49bd3060119e20d"
	railwayMainMapContentHash = "c8821c38bfce2288ee6a42045e1b4a2ab0815fc3590c67687c262c784abc6d52"
	railwayMainMapMetaHash    = "096ada1a6e30f802ac54a610af2b2a06880394bfbf6f617af7cef4a265682b6d"
	railwayStockMapName       = "main-map.groundwork-simulator-map"
	railwayStockMapHash       = "3e19701655bd26f81b9f7c8634b12ba7d71ca3de34fc8f107189cb5f4c7fad42"
	railwayMapHelperName      = "Main_Railway_Map.exe"
	railwayMapHelperHash      = "11cf521352f6233400516dbc72170562d1ecd4b56bf100385bea59f6f31c7f5b"
	railwayMapDeltaName       = "Main_Perimeter_Loading_Stops_Map_Delta.json"
	railwayMapDeltaHash       = "64a1dcbfa2bf99fe9408ea4784d644401d80184c51af5fe2a7e250e0af82d5b9"
)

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
	if sourceHash != railwayStockMapHash {
		// The two bundled quarry maps are available independently of this overlay.
		return managedFile{}, nil
	}
	if digest(catalog.railMapHelper) != railwayMapHelperHash || digest(catalog.railMapDelta) != railwayMapDeltaHash {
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
	delta := filepath.Join(stage, railwayMapDeltaName)
	if err := os.WriteFile(delta, catalog.railMapDelta, 0600); err != nil {
		return managedFile{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := railwayMapCommand(ctx, helper, maps, delta)
	cmd.Dir = stage
	if text, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return managedFile{}, fmt.Errorf("building the railway map timed out: %w", ctx.Err())
		}
		return managedFile{}, fmt.Errorf("building the railway map failed: %w (%s)", err, strings.TrimSpace(string(text)))
	}
	return loadRailwayMainMap(filepath.Join(maps, filepath.Base(destination)))
}

func loadRailwayMainMap(path string) (managedFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return managedFile{}, err
	}
	hash := digest(data)
	if hash != railwayMainMapArchiveHash {
		if err := verifyRailwayMainMap(bytes.NewReader(data), int64(len(data))); err != nil {
			return managedFile{}, fmt.Errorf("railway loading stops map failed verification: %w", err)
		}
	}
	return managedFile{modID: railID, name: railwayMainMapName, hash: hash, data: data}, nil
}

// railwayMapHash recognizes a previously generated map without requiring the
// stock map to still exist. It preserves same-name maps with different content.
func railwayMapHash(path string) (string, error) {
	hash, err := currentHash(path)
	if err != nil || hash == "" || hash == railwayMainMapArchiveHash {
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
		{"manifest.json", 1575},
		{"project.json", 16691208},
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
	content := sha256.New()
	for i, member := range archive.File {
		expected := members[i]
		if member.Name != expected.name || member.UncompressedSize64 != expected.size {
			return fmt.Errorf("unexpected railway map member %s", member.Name)
		}
		stream, err := member.Open()
		if err != nil {
			return err
		}
		if i == 0 {
			data, readErr := io.ReadAll(io.LimitReader(stream, int64(expected.size)+1))
			stream.Close()
			if readErr != nil {
				return readErr
			}
			if digest(data) != railwayMainMapMetaHash {
				return errors.New("railway map manifest failed verification")
			}
			continue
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
	if hex.EncodeToString(content.Sum(nil)) != railwayMainMapContentHash {
		return errors.New("railway map content failed verification")
	}
	return nil
}
