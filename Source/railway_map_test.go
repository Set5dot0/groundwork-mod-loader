package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func testMapFixtures(t *testing.T) (modCatalog, [2]string, [2]string) {
	t.Helper()
	paths := [2]string{os.Getenv("RAILWAY_OLD_STOCK"), os.Getenv("RAILWAY_NEW_STOCK")}
	outputs := [2]string{os.Getenv("RAILWAY_OLD_OUTPUT"), os.Getenv("RAILWAY_NEW_OUTPUT")}
	if paths[0] == "" || paths[1] == "" || outputs[0] == "" || outputs[1] == "" {
		t.Skip("set exact old/new stock and output fixture paths")
	}
	mods := os.Getenv("RAILWAY_MODS")
	if mods == "" {
		mods = filepath.Join("..", "Mods")
	}
	catalog, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	for i, path := range paths {
		if hash, err := fileDigest(path); err != nil || hash != railwayMapRevisions[i].stockHash {
			t.Fatalf("stock fixture %d: %s %v", i, hash, err)
		}
		data, err := os.ReadFile(outputs[i])
		if err != nil {
			t.Fatal(err)
		}
		if err := railwayMapByName(railwayMainMapName).verify(bytes.NewReader(data), int64(len(data)), &railwayMapRevisions[i]); err != nil {
			t.Fatalf("output fixture %d: %v", i, err)
		}
	}
	return catalog, paths, outputs
}

func fixtureRoot(t *testing.T, source string) (string, string) {
	t.Helper()
	root := t.TempDir()
	maps := filepath.Join(root, "assets", "maps")
	if err := os.MkdirAll(maps, 0755); err != nil {
		t.Fatal(err)
	}
	stock := filepath.Join(maps, railwayStockMapName)
	if err := copyFile(source, stock); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(stock, 0444); err != nil {
		t.Fatal(err)
	}
	return root, stock
}

func TestExactStockRevisionBuilds(t *testing.T) {
	catalog, sources, _ := testMapFixtures(t)
	helper := os.Getenv("RAILWAY_HOST_HELPER")
	if helper == "" {
		t.Skip("set the native-host build of the exact bundled helper source")
	}
	original := railwayMapCommandForBuild
	railwayMapCommandForBuild = func(ctx context.Context, _ string, maps, delta string) *exec.Cmd {
		return exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
	}
	t.Cleanup(func() { railwayMapCommandForBuild = original })
	for i, source := range sources {
		t.Run(railwayMapRevisions[i].stockHash[:12], func(t *testing.T) {
			root, stock := fixtureRoot(t, source)
			file, err := railwayMapByName(railwayMainMapName).prepare(catalog, root)
			if err != nil {
				t.Fatal(err)
			}
			if file.name != railwayMainMapName || file.modID != railID || file.hash != digest(file.data) {
				t.Fatal("incorrect managed map result")
			}
			if err := railwayMapByName(railwayMainMapName).verify(bytes.NewReader(file.data), int64(len(file.data)), &railwayMapRevisions[i]); err != nil {
				t.Fatal(err)
			}
			if hash, err := fileDigest(stock); err != nil || hash != railwayMapRevisions[i].stockHash {
				t.Fatalf("stock was changed: %s %v", hash, err)
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(railwayMainMapName))); !os.IsNotExist(err) {
				t.Fatal("generation published a map before the transaction")
			}
		})
	}
}

func TestExistingMapSurvivesStockUpgrade(t *testing.T) {
	_, sources, outputs := testMapFixtures(t)
	for i, output := range outputs {
		root, stock := fixtureRoot(t, sources[1-i])
		destination := filepath.Join(root, filepath.FromSlash(railwayMainMapName))
		if err := copyFile(output, destination); err != nil {
			t.Fatal(err)
		}
		before, _ := os.ReadFile(destination)
		// Reusing an installed recognized map must not require or invoke a
		// builder or delta, and must preserve its exact bytes and identity.
		file, err := railwayMapByName(railwayMainMapName).prepare(modCatalog{}, root)
		if err != nil || file.name != railwayMainMapName || !bytes.Equal(file.data, before) {
			t.Fatalf("existing map was not retained: %v", err)
		}
		after, _ := os.ReadFile(destination)
		if !bytes.Equal(before, after) {
			t.Fatal("installed map changed")
		}
		if hash, _ := fileDigest(stock); hash != railwayMapRevisions[1-i].stockHash {
			t.Fatal("stock map changed during reuse")
		}
	}
}

func TestUnknownAndTamperedMaps(t *testing.T) {
	catalog, sources, outputs := testMapFixtures(t)
	root, stock := fixtureRoot(t, sources[1])
	broken := catalog
	broken.railMapHelper = []byte("tampered helper")
	if _, err := railwayMapByName(railwayMainMapName).prepare(broken, root); err == nil {
		t.Fatal("tampered builder was accepted")
	}
	broken = catalog
	broken.railMapDeltas = map[string][]byte{railwayMapRevisions[1].deltaName: []byte("tampered delta")}
	if _, err := railwayMapByName(railwayMainMapName).prepare(broken, root); err == nil {
		t.Fatal("tampered delta was accepted")
	}
	if err := os.Chmod(stock, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stock, []byte("unknown stock revision"), 0644); err != nil {
		t.Fatal(err)
	}
	if file, err := railwayMapByName(railwayMainMapName).prepare(modCatalog{}, root); err != nil || file.name != "" {
		t.Fatalf("unknown stock did not preserve quarry-map fallback: %v", err)
	}
	destination := filepath.Join(root, filepath.FromSlash(railwayMainMapName))
	if err := copyFile(outputs[0], destination); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("different same-name map"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := railwayMapByName(railwayMainMapName).prepare(catalog, root); err == nil {
		t.Fatal("different existing map was accepted")
	}
	data, _ := os.ReadFile(destination)
	if string(data) != "different same-name map" {
		t.Fatal("different existing map was overwritten")
	}
}

func TestLowTrackMapPaths(t *testing.T) {
	stock := os.Getenv("RAILWAY_LOW_STOCK")
	if stock == "" {
		t.Skip("set exact stock fixture for the Low Track map")
	}
	legacy, low := railwayMapByName(railwayMainMapName), railwayMapByName(railwayLowMapName)
	root, original := fixtureRoot(t, stock)
	if err := os.Chmod(original, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(original, []byte("unsupported stock survey"), 0644); err != nil {
		t.Fatal(err)
	}
	if output, err := low.prepare(modCatalog{}, root); err != nil || output.name != "" {
		t.Fatalf("unsupported survey should skip Low Track: %v", err)
	}
	current := os.Getenv("RAILWAY_LEGACY_OUTPUT")
	if err := copyFile(current, filepath.Join(root, legacy.name)); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(current, filepath.Join(root, low.name)); err != nil {
		t.Fatal(err)
	}
	if _, err := low.prepare(modCatalog{}, root); err == nil {
		t.Fatal("the legacy map must not validate as the Low Track map")
	}
	if _, err := legacy.prepare(modCatalog{}, root); err != nil {
		t.Fatalf("legacy Loading Stops must remain usable: %v", err)
	}
}
