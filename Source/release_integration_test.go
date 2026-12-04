package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReleasePendingRecoveryPreservesNewSteamExecutable(t *testing.T) {
	stock := os.Getenv("HOPPER_TEST_STOCK")
	if stock == "" {
		t.Skip("requires HOPPER_TEST_STOCK")
	}
	game := t.TempDir()
	active := filepath.Join(game, "game.exe")
	if err := copyFile(stock, active); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(game, installDirName)
	pending := filepath.Join(data, "pending")
	if err := os.MkdirAll(pending, 0700); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(pending, "changes.json"), []fileChange{
		{Name: "game.exe", Before: previousGameStockSHA256, After: previousGameMenuSHA256},
	}); err != nil {
		t.Fatal(err)
	}
	install := installation{root: game, dataDir: data, catalog: modCatalog{}}
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(active, stockHash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Fatalf("earlier transaction was left pending: %v", err)
	}
}

func releaseInstallFixture(t *testing.T) (modCatalog, string, Launcher) {
	t.Helper()
	mods, stock := os.Getenv("HOPPER_TEST_MODS"), os.Getenv("HOPPER_TEST_STOCK")
	if mods == "" || stock == "" {
		t.Skip("requires HOPPER_TEST_MODS and HOPPER_TEST_STOCK")
	}
	catalog, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	game := t.TempDir()
	if err := copyFile(stock, filepath.Join(game, "game.exe")); err != nil {
		t.Fatal(err)
	}
	return catalog, game, Launcher{GameDir: game, catalog: catalog}
}

func TestReleaseSteamUpgrade(t *testing.T) {
	oldStock := os.Getenv("PREVIOUS_TEST_STOCK")
	if oldStock == "" {
		t.Skip("requires PREVIOUS_TEST_STOCK")
	}
	catalog, game, launcher := releaseInstallFixture(t)
	data := filepath.Join(game, installDirName)
	if err := os.MkdirAll(data, 0700); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(data, "original-0.1.4.8.exe.bak")
	if err := copyFile(oldStock, backup); err != nil {
		t.Fatal(err)
	}
	var titan managedFile
	for _, file := range catalog.files {
		if file.modID == titanID {
			titan = file
			break
		}
	}
	if titan.name == "" {
		t.Fatal("Titan Canyon asset missing")
	}
	mapPath := filepath.Join(game, filepath.FromSlash(titan.name))
	if err := os.MkdirAll(filepath.Dir(mapPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mapPath, titan.data, 0600); err != nil {
		t.Fatal(err)
	}
	manualMap := filepath.Join(filepath.Dir(mapPath), "manual.groundwork-simulator-map")
	if err := os.WriteFile(manualMap, []byte("external map"), 0600); err != nil {
		t.Fatal(err)
	}
	// Steam replaced game.exe after the earlier launcher staged a change.
	pending := filepath.Join(data, "pending")
	if err := os.Mkdir(pending, 0700); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(pending, "changes.json"), []fileChange{
		{Name: titan.name, After: titan.hash},
		{Name: "game.exe", Before: previousGameStockSHA256, After: previousGameMenuSHA256},
	}); err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply([]string{titanID, slotsID, hopperID}); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(filepath.Join(game, "game.exe"), catalog.profiles[profile{menu: true, slots: true, hopper: true}]); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(mapPath, titan.hash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Fatalf("earlier transaction was left pending: %v", err)
	}
	if err := launcher.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(filepath.Join(game, "game.exe"), stockHash); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(backup, previousGameStockSHA256); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mapPath); !os.IsNotExist(err) {
		t.Fatalf("launcher-owned map was not removed: %v", err)
	}
	if _, err := os.Stat(manualMap); err != nil {
		t.Fatalf("external map was changed: %v", err)
	}
}

func TestReleaseAllSelections(t *testing.T) {
	catalog, _, _ := releaseInstallFixture(t)
	mods := []string{menuID, titanID, railID, slotsID, coupeID, tankerID, dumpID, hopperID}
	for flags := 0; flags < 1<<len(mods); flags++ {
		var selected []string
		for bit, mod := range mods {
			if flags&(1<<bit) != 0 {
				selected = append(selected, mod)
			}
		}
		key, err := catalog.profileFor(selected)
		if err != nil || !catalog.knows(catalog.profiles[key]) {
			t.Fatalf("selection %v has no recognized profile: %v", selected, err)
		}
	}
}

func TestReleaseQuarryHopperHotfixUpgrade(t *testing.T) {
	previous := os.Getenv("HOPPER_TEST_PRE_HOTFIX")
	if previous == "" {
		t.Skip("requires the v0.2.79 Quarry Hopper game executable")
	}
	const previousHopperHash = "d48bbfc6700bc194fa79bf88cc80fba687b8fa6826d008f97c33412225d2952a"
	if err := verifyFile(previous, previousHopperHash); err != nil {
		t.Fatal(err)
	}
	catalog, game, launcher := releaseInstallFixture(t)
	active := filepath.Join(game, "game.exe")
	if err := os.Remove(active); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(previous, active); err != nil {
		t.Fatal(err)
	}
	fixed := catalog.profiles[profile{hopper: true}]
	if fixed == "" || fixed == previousHopperHash {
		t.Fatal("expected a replacement profile for Quarry Hopper")
	}
	if err := launcher.Apply([]string{hopperID}); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(active, fixed); err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply(nil); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(active, stockHash); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseRailwayExecutableRoundTrip(t *testing.T) {
	catalog, game, _ := releaseInstallFixture(t)
	stock := filepath.Join(game, "game.exe")
	for _, key := range []profile{
		{menu: true, railway: true},
		{menu: true, railway: true, slots: true, coupe: true, tanker: true, dump: true, hopper: true},
	} {
		output := filepath.Join(game, "game-modified.exe")
		desired := catalog.profiles[key]
		if err := catalog.realize(stock, output, desired); err != nil {
			t.Fatal(err)
		}
		restored := filepath.Join(game, "game-restored.exe")
		if err := catalog.restoreStock(output, restored, desired); err != nil {
			t.Fatal(err)
		}
		if err := verifyFile(restored, stockHash); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{output, restored} {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}
