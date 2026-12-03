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
	"slices"
	"strings"
	"time"
)

// The Windows implementation hides the builder console. Tests substitute the
// same builder compiled for the host; release execution always uses the pinned
// bundled Windows helper.
var railwayMapCommandForBuild func(context.Context, string, string, string) *exec.Cmd = railwayMapCommand

const (
	railwayMainMapName      = "assets/maps/main-map-perimeter-railway-loading-stops.groundwork-simulator-map"
	railwayLowMapName       = "assets/maps/main-map-perimeter-railway-loading-stops-low-track.groundwork-simulator-map"
	railwayEarthworkMapName = "assets/maps/main-map-perimeter-railway-loading-stops-earthwork.groundwork-simulator-map"
	railwayStockMapName     = "main-map.groundwork-simulator-map"
	railwayMapHelperName    = "Main_Railway_Map.exe"
	railwayMapHelperHash    = "a84c492729f7bd58374bb37ec5eff605b5537f08397ffb7a84bd3d9ae35b5170"
)

type railwayMapRevision struct {
	stockHash, deltaName, deltaHash, archiveHash, contentHash, metaHash string
	manifestSize, projectSize                                           uint64
}

type railwayMapSpec struct {
	name      string
	revisions []railwayMapRevision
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

var railwayLowMapRevisions = [...]railwayMapRevision{
	{
		stockHash:    "3e19701655bd26f81b9f7c8634b12ba7d71ca3de34fc8f107189cb5f4c7fad42",
		deltaName:    "Main_Perimeter_Loading_Stops_Low_Track_Map_Delta.json",
		deltaHash:    "37e1997e49845a9c419d7270ca9c01b71d8f53bdb123013c206901ee34d1a974",
		archiveHash:  "91ff98f66db1e7f3e28be8496852c015d96add106d3f324663f45403dbe779c9",
		contentHash:  "88a7f415b1b8ee40190c98daeec15f797512c24d645bf4cbf867e47b6a5da60b",
		metaHash:     "ad2178261779bda5be68edd595f21e21f76e206c4a97b9f96ee8808601998d72",
		manifestSize: 1578,
		projectSize:  16691211,
	},
}

var railwayEarthworkRevisions = [...]railwayMapRevision{
	{
		stockHash:    "3e19701655bd26f81b9f7c8634b12ba7d71ca3de34fc8f107189cb5f4c7fad42",
		deltaName:    "Main_Perimeter_Loading_Stops_Earthwork_Map_Delta.json",
		deltaHash:    "22078577e98260b4f4a47a3952208f8cebed3ca08b241aeb11ad023f6b21e2a4",
		archiveHash:  "5910f17b699a26969a8586bc43de7db4fba00160fca075fe34fde297dd82e357",
		contentHash:  "2ed2b18474c92d4a36891d39897158f08155cad55902cf9cf508348a34c42f64",
		metaHash:     "7bd7a87f1fb357cbd8618656294a5ae632331e5277ab8f545c8a79510ad85058",
		manifestSize: 1590,
		projectSize:  16691223,
	},
	{
		stockHash:    "7b6952967f08c51c56c0557e05d6a7e257ba46c9bb01a7f9f6953dc638660b1d",
		deltaName:    "Map_Deltas/7b6952967f08/Main_Perimeter_Loading_Stops_Earthwork_Map_Delta.json",
		deltaHash:    "2903ee1652a2cfcb33406d9c38a2336b0dd48d58fa042477e532ed197c88b447",
		archiveHash:  "06855bc05b480d80f82cf7e6023e7e9359ee12c4b907d606a4a7037556809460",
		contentHash:  "574e3de7c253071ba873a1004a1a9954e05f9e5657375b0f5d90f2f9b4d23152",
		metaHash:     "ea1767ee750cd0e2174b7cefaf4357c4a7d486c7e00c751f9b9ec119d23bfbb7",
		manifestSize: 1618,
		projectSize:  16691547,
	},
}

var railwayMaps = [...]railwayMapSpec{
	{name: railwayMainMapName, revisions: railwayMapRevisions[:]},
	{name: railwayLowMapName, revisions: railwayLowMapRevisions[:]},
	{name: railwayEarthworkMapName, revisions: slices.Concat(railwayEarthworkRevisions[:], earthworkV071Revisions[:], earthworkV072Revisions[:], earthworkV073Revisions[:], refinedEarthworkRevisions[:])},
}

const retiredRailwayMapDir = installDirName + "/retired-railway-maps/"

var retiredRailwayMapNames = [...]string{
	railwayMainMapName,
	railwayLowMapName,
	"assets/maps/Flat_Railway_No_17_Freight.groundwork-simulator-map",
	"assets/maps/Flat_Railway_No_17_Freight_Quarry_Track.groundwork-simulator-map",
}

// Keep the original bytes outside the game's map directory so existing saves
// can use the map again if the player restores it.
func (install installation) retireRailwayMaps(owned map[string]string) ([]fileChange, error) {
	var changes []fileChange
	for _, name := range retiredRailwayMapNames {
		hash := owned[name]
		if hash == "" {
			continue
		}
		original := install.destination(name)
		current, err := currentHash(original)
		if err != nil {
			return nil, err
		}
		delete(owned, name)
		if current != hash {
			continue
		}
		backup := retiredRailwayMapDir + hash + "/" + filepath.Base(name)
		saved, err := currentHash(install.destination(backup))
		if err != nil {
			return nil, err
		}
		if saved == "" {
			data, err := os.ReadFile(original)
			if err != nil {
				return nil, err
			}
			changes = append(changes, fileChange{Name: backup, After: hash, data: data})
		} else if saved != hash {
			return nil, fmt.Errorf("the retired railway map backup for %s has changed", filepath.Base(name))
		}
		changes = append(changes, fileChange{Name: name, Before: hash})
	}
	return changes, nil
}

func validRetiredRailwayBackup(change fileChange) bool {
	if change.Before != "" || change.After == "" || !validDigestOrEmpty(change.After) {
		return false
	}
	if change.Name == previousEarthworkBackup(change.After) {
		return true
	}
	prefix := retiredRailwayMapDir + change.After + "/"
	name, ok := strings.CutPrefix(change.Name, prefix)
	return ok && slices.Contains(retiredRailwayMapNames[:], "assets/maps/"+name)
}

func railwayMapByName(name string) *railwayMapSpec {
	for i := range railwayMaps {
		if railwayMaps[i].name == name {
			return &railwayMaps[i]
		}
	}
	return nil
}

func (spec railwayMapSpec) revisionForStock(hash string) *railwayMapRevision {
	for i := range spec.revisions {
		if spec.revisions[i].deltaName != "" && spec.revisions[i].stockHash == hash {
			return &spec.revisions[i]
		}
	}
	return nil
}

func (spec railwayMapSpec) knownArchive(hash string) bool {
	for _, revision := range spec.revisions {
		if revision.archiveHash == hash {
			return true
		}
	}
	return false
}

// Railway Main Map generation uses a temporary copy of the local stock map.
// The caller commits only the verified output with the other managed files.
func (spec railwayMapSpec) prepare(catalog modCatalog, root string) (managedFile, error) {
	destination := filepath.Join(root, filepath.FromSlash(spec.name))
	active, err := spec.fileHash(destination)
	if err != nil {
		return managedFile{}, err
	}
	if active != "" {
		return spec.load(destination, nil)
	}
	source := filepath.Join(filepath.Dir(destination), railwayStockMapName)
	sourceHash, err := currentHash(source)
	if err != nil {
		return managedFile{}, err
	}
	revision := spec.revisionForStock(sourceHash)
	if revision == nil {
		// An existing valid map can still load when the stock revision differs.
		return managedFile{}, nil
	}
	mapDelta := catalog.railMapDeltas[revision.deltaName]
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
	return spec.load(filepath.Join(maps, filepath.Base(destination)), revision)
}

func (spec railwayMapSpec) load(path string, revision *railwayMapRevision) (managedFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return managedFile{}, err
	}
	hash := digest(data)
	if (revision != nil && hash != revision.archiveHash) || (revision == nil && !spec.knownArchive(hash)) {
		if err := spec.verify(bytes.NewReader(data), int64(len(data)), revision); err != nil {
			return managedFile{}, fmt.Errorf("railway map failed verification: %w", err)
		}
	}
	return managedFile{modID: railID, name: spec.name, hash: hash, data: data}, nil
}

// fileHash recognizes a previously generated map without requiring the
// stock map to still exist. It preserves same-name maps with different content.
func (spec railwayMapSpec) fileHash(path string) (string, error) {
	hash, err := currentHash(path)
	if err != nil || hash == "" || spec.knownArchive(hash) {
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
	if err := spec.verify(file, info.Size(), nil); err != nil {
		return "", fmt.Errorf("a different file already occupies %s: %w", path, err)
	}
	return hash, nil
}

func (spec railwayMapSpec) verify(reader io.ReaderAt, size int64, revision *railwayMapRevision) error {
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
		for i := range spec.revisions {
			if spec.revisions[i].metaHash == metaHash {
				revision = &spec.revisions[i]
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
