package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestRefineInstalledEarthwork(t *testing.T) {
	for _, fixtureCase := range []struct {
		variable string
		survey   int
		revision *railwayMapRevision
	}{
		{"RAILWAY_EARTHWORK_ORIGINAL", 0, &railwayEarthworkRevisions[0]},
		{"RAILWAY_EARTHWORK_ALTERNATE", 1, &railwayEarthworkRevisions[1]},
		{"RAILWAY_EARTHWORK_V071_ORIGINAL", 0, &earthworkV071Revisions[0]},
		{"RAILWAY_EARTHWORK_V071_ALTERNATE", 1, &earthworkV071Revisions[1]},
		{"RAILWAY_EARTHWORK_V072_ORIGINAL", 0, &earthworkV072Revisions[0]},
		{"RAILWAY_EARTHWORK_V072_ALTERNATE", 1, &earthworkV072Revisions[1]},
		{"RAILWAY_EARTHWORK_V073_ORIGINAL", 0, &earthworkV073Revisions[0]},
		{"RAILWAY_EARTHWORK_V073_ALTERNATE", 1, &earthworkV073Revisions[1]},
	} {
		t.Run(fixtureCase.variable, func(t *testing.T) {
			fixture := os.Getenv(fixtureCase.variable)
			if fixture == "" {
				t.Skip("set the exact stock-survey Earthwork fixture")
			}
			spec := railwayMapByName(railwayEarthworkMapName)
			original, err := spec.load(fixture, fixtureCase.revision)
			if err != nil {
				t.Fatal(err)
			}
			install := retirementFixture(t, map[string]string{spec.name: original.hash})
			key := profile{menu: true, railway: true}
			install.catalog.profiles[key] = install.catalog.profiles[profile{}]
			putTestMap(t, install, spec.name, original.data)
			selected := []string{menuID, railID}
			changes, err := install.plan(key, selected)
			if err != nil {
				t.Fatal(err)
			}
			if len(changes) != 4 || changes[0].Name != previousEarthworkBackup(original.hash) || changes[1].Name != spec.name {
				t.Fatalf("expected backup, map replacement, executable check and ownership update: %v", len(changes))
			}
			for _, change := range changes {
				if !install.validChange(change) {
					t.Fatalf("recovery rejects %s", change.Name)
				}
			}
			if err := install.execute(changes); err != nil {
				t.Fatal(err)
			}
			after, err := spec.load(install.destination(spec.name), &refinedEarthworkRevisions[fixtureCase.survey])
			if err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(install.destination(previousEarthworkBackup(original.hash)), original.hash); err != nil {
				t.Fatal(err)
			}
			checkEarthworkTerrainChanges(t, original, after)
			if fixtureCase.revision == &earthworkV073Revisions[fixtureCase.survey] {
				checkEarthworkProtectedTerrain(t, original, after)
			}
			if changes, err := install.plan(key, selected); err != nil || len(changes) != 0 {
				t.Fatalf("repeat Apply should be a no-op: %v, %d changes", err, len(changes))
			}
			putTestMap(t, install, spec.name, []byte("different user map"))
			if _, err := install.plan(key, selected); err == nil {
				t.Fatal("a different map was accepted for replacement")
			}
		})
	}
}

func checkEarthworkTerrainChanges(t *testing.T, original, updated managedFile) {
	t.Helper()
	before, err := zip.NewReader(bytes.NewReader(original.data), int64(len(original.data)))
	if err != nil {
		t.Fatal(err)
	}
	after, err := zip.NewReader(bytes.NewReader(updated.data), int64(len(updated.data)))
	if err != nil {
		t.Fatal(err)
	}
	var materialChanged, surfaceChanged, grassChanged bool
	for i, old := range before.File {
		next := after.File[i]
		if old.Name != next.Name {
			t.Fatalf("unexpected map member %s", next.Name)
		}
		if old.CRC32 == next.CRC32 {
			continue
		}
		switch {
		case old.Name == "manifest.json":
		case old.Name == "terrain/material-surface.u8":
			materialChanged = true
		case old.Name == "terrain/base-surface.u8" || old.Name == "terrain/runtime-surface.u8":
			surfaceChanged = true
		case old.Name == "terrain/base-grass.u8" || old.Name == "terrain/runtime-grass.u8":
			grassChanged = true
		case old.Name == "project.json" || old.Name == "terrain/base-height.f32" || old.Name == "terrain/runtime-height.f32":
		default:
			t.Fatalf("unexpected changed map member %s", filepath.Base(old.Name))
		}
	}
	if !materialChanged || !surfaceChanged || !grassChanged {
		t.Fatal("the shoulder update needs native surface, material, and grass changes")
	}
}

func checkEarthworkProtectedTerrain(t *testing.T, original, updated managedFile) {
	t.Helper()
	read := func(file managedFile, name string) []byte {
		t.Helper()
		archive, err := zip.NewReader(bytes.NewReader(file.data), int64(len(file.data)))
		if err != nil {
			t.Fatal(err)
		}
		for _, member := range archive.File {
			if member.Name == "terrain/"+name {
				data, err := readZipEntry(member, 16*1024*1024)
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
		}
		t.Fatalf("missing terrain layer %s", name)
		return nil
	}
	protection := read(original, "protected.u8")
	water := read(original, "water-depth.f32")
	baseSurface := read(original, "base-surface.u8")
	runtimeSurface := read(original, "runtime-surface.u8")
	road := func(code byte) bool {
		code &= 0x3f
		return code == 2 || code == 3 || code == 8
	}
	locked := make([]bool, len(protection))
	for i, flag := range protection {
		depth := math.Float32frombits(binary.LittleEndian.Uint32(water[i*4:]))
		locked[i] = flag != 0 || depth > .001 || road(baseSurface[i]) || road(runtimeSurface[i])
	}
	layers := []struct {
		name  string
		width int
	}{
		{"base-height.f32", 4}, {"runtime-height.f32", 4},
		{"base-surface.u8", 1}, {"runtime-surface.u8", 1},
		{"base-grass.u8", 1}, {"runtime-grass.u8", 1},
	}
	for _, layer := range layers {
		before, after := read(original, layer.name), read(updated, layer.name)
		for i, keep := range locked {
			start := i * layer.width
			end := start + layer.width
			if keep && !bytes.Equal(before[start:end], after[start:end]) {
				t.Fatalf("protected, wet, or road terrain changed in %s at sample %d", layer.name, i)
			}
		}
	}
	before, after := read(original, "material-surface.u8"), read(updated, "material-surface.u8")
	for i, value := range before {
		if (value == 2 || value == 3) && value != after[i] {
			t.Fatalf("fine gravel or asphalt changed at texel %d", i)
		}
	}
}
