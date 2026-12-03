package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRebuildDamagedLauncherBackup(t *testing.T) {
	_, game, launcher := releaseInstallFixture(t)
	dataDir := filepath.Join(game, installDirName)
	if err := os.Mkdir(dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(dataDir, "original-"+gameVersion+".exe.bak")
	executable := filepath.Join(game, "game.exe")
	for _, step := range []struct {
		name     string
		apply    func() error
		expected string
	}{
		{"apply from stock", func() error { return launcher.Apply([]string{menuID}) }, menuHash},
		{"restore from Menu Selector", func() error { return launcher.apply(nil) }, stockHash},
	} {
		t.Run(step.name, func(t *testing.T) {
			damaged := []byte(step.name + " damaged backup")
			// Replace the backup so the test also works if snapshots use links.
			if err := placeFile(backup, func(file *os.File) error {
				_, err := file.Write(damaged)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if err := step.apply(); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(executable, step.expected); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(backup, stockHash); err != nil {
				t.Fatal(err)
			}
			archives, err := filepath.Glob(filepath.Join(dataDir, "invalid-original-*", filepath.Base(backup)))
			if err != nil {
				t.Fatal(err)
			}
			for _, archive := range archives {
				if verifyFile(archive, digest(damaged)) == nil {
					return
				}
			}
			t.Fatal("damaged backup was not kept")
		})
	}
}

func TestKeepDamagedBackupWhenStockCannotBeRebuilt(t *testing.T) {
	install := retirementFixture(t, map[string]string{})
	executable := install.destination("game.exe")
	before, err := currentHash(executable)
	if err != nil {
		t.Fatal(err)
	}
	stock := "original-" + gameVersion + ".exe.bak"
	damaged := []byte("damaged backup with no exact original available")
	putTestMap(t, install, installDirName+"/"+stock, damaged)
	// An older recognized profile can be known to the launcher even though
	// exact restoration requires its original standalone backup.
	install.catalog.patches = nil
	install.catalog.olderRailway = []string{before}
	after := filepath.Join(t.TempDir(), "game.exe")
	if err := install.buildExecutable(fileChange{Name: "game.exe", Before: before, After: stockHash}, executable, after); err == nil {
		t.Fatal("rebuild should require a usable source")
	}
	if err := verifyFile(filepath.Join(install.dataDir, stock), digest(damaged)); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(executable, before); err != nil {
		t.Fatal(err)
	}
}

func TestApplyCleansOrphanedTransactionDirectories(t *testing.T) {
	install := retirementFixture(t, map[string]string{})
	launcher := Launcher{GameDir: install.root, catalog: install.catalog}
	var orphans []string
	for _, prefix := range []string{"stage-", "complete-"} {
		dir, err := os.MkdirTemp(install.dataDir, prefix)
		if err != nil {
			t.Fatal(err)
		}
		orphans = append(orphans, dir)
		if err := os.WriteFile(filepath.Join(dir, "after-0.base"), []byte("staged data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	protected := []string{
		installDirName + "/stage-keep/user-file",
		installDirName + "/complete-keep/user-file",
		installDirName + "/invalid-original-7/user-file",
		installDirName + "/stage-99",
	}
	for _, name := range protected {
		putTestMap(t, install, name, []byte("keep"))
	}
	if err := launcher.Apply(nil); err != nil {
		t.Fatal(err)
	}
	for _, dir := range orphans {
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("orphan %s remains: %v", filepath.Base(dir), err)
		}
	}
	for _, name := range protected {
		if err := verifyFile(install.destination(name), digest([]byte("keep"))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInterruptedPlayVanillaKeepsSteamVerifiedStock(t *testing.T) {
	catalog, game, launcher := releaseInstallFixture(t)
	if err := launcher.Apply([]string{menuID}); err != nil {
		t.Fatal(err)
	}
	install := installation{root: game, dataDir: filepath.Join(game, installDirName), catalog: catalog}
	changes, err := install.plan(profile{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pending := writePendingTestTransaction(t, install, changes)
	if err := copyFile(os.Getenv("HOPPER_TEST_STOCK"), install.destination("game.exe")); err != nil {
		t.Fatal(err)
	}
	// A separate custom map conflict prevents the next Apply from replacing
	// the executable after recovery and lets the test check that exact state.
	titan := testTitanFile(t, catalog)
	putTestMap(t, install, titan.name, []byte("custom map"))
	if err := launcher.Apply([]string{titanID}); err == nil || !strings.Contains(err.Error(), "a different file already uses") {
		t.Fatalf("expected the unrelated custom map conflict, got %v", err)
	}
	if err := verifyFile(install.destination("game.exe"), stockHash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pending); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("original transaction did not finish recovery: %v", err)
	}
}

func TestMapOnlyApplyChecksExecutableBeforeCommit(t *testing.T) {
	catalog, game, launcher := releaseInstallFixture(t)
	selected := []string{titanID}
	if err := launcher.Apply(selected); err != nil {
		t.Fatal(err)
	}
	install := installation{root: game, dataDir: filepath.Join(game, installDirName), catalog: catalog}
	titan := testTitanFile(t, catalog)
	if err := os.Remove(install.destination(titan.name)); err != nil {
		t.Fatal(err)
	}
	key, err := catalog.profileFor(selected)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := install.plan(key, selected)
	if err != nil {
		t.Fatal(err)
	}
	gameIndex := slices.IndexFunc(changes, func(change fileChange) bool { return change.Name == "game.exe" })
	if gameIndex < 0 || changes[gameIndex].After != menuHash || changes[gameIndex].Before != menuHash {
		t.Fatal("map-only change should guard its Menu Selector executable")
	}
	if err := copyFile(os.Getenv("HOPPER_TEST_STOCK"), install.destination("game.exe")); err != nil {
		t.Fatal(err)
	}
	if err := install.execute(changes); err == nil || !strings.Contains(err.Error(), "game.exe changed outside the launcher") {
		t.Fatalf("expected the Steam Verify conflict, got %v", err)
	}
	if err := verifyFile(install.destination("game.exe"), stockHash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination(titan.name)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("map was changed despite the executable conflict: %v", err)
	}
	if _, err := os.Stat(filepath.Join(install.dataDir, "pending")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a transaction was published after the executable conflict: %v", err)
	}
	if err := launcher.Apply(selected); err != nil {
		t.Fatalf("retry against the verified executable failed: %v", err)
	}
	if err := verifyFile(install.destination("game.exe"), menuHash); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(titan.name), titan.hash); err != nil {
		t.Fatal(err)
	}
}

func TestRollbackPreservesConflictingFilesAndRestoresIndependentFiles(t *testing.T) {
	install := retirementFixture(t, map[string]string{})
	mapName := "assets/maps/Titan_Canyon.groundwork-simulator-map"
	config := railwayAudioDir + "RailwaySound.json"
	mapData, cfgBefore, cfgAfter, cfgCustom := []byte("new map"), []byte("old settings"), []byte("new settings"), []byte("user settings")
	install.catalog.files = []managedFile{{name: mapName}}
	putTestMap(t, install, config, cfgBefore)
	changes := []fileChange{
		{Name: mapName, After: digest(mapData), data: mapData},
		{Name: config, Before: digest(cfgBefore), After: digest(cfgAfter), data: cfgAfter},
	}
	pending := writePendingTestTransaction(t, install, changes)
	for i, change := range changes {
		if err := install.put(pending, i, change, false); err != nil {
			t.Fatal(err)
		}
	}
	putTestMap(t, install, config, cfgCustom)
	if err := install.recover(); err == nil || !strings.Contains(err.Error(), config+" changed outside the launcher") {
		t.Fatalf("expected the external file conflict, got %v", err)
	}
	if err := verifyFile(install.destination(config), digest(cfgCustom)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination(mapName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the independently created map should have been rolled back: %v", err)
	}
	putTestMap(t, install, config, cfgAfter)
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(config), digest(cfgBefore)); err != nil {
		t.Fatal(err)
	}
}

func TestRollbackKeepsArchiveBesideConflictingMap(t *testing.T) {
	name := railwayMainMapName
	original, custom := []byte("original Railway map"), []byte("custom user map")
	hash := digest(original)
	install := retirementFixture(t, map[string]string{name: hash})
	putTestMap(t, install, name, original)
	changes, err := install.plan(profile{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pending := writePendingTestTransaction(t, install, changes)
	for i, change := range changes {
		if err := install.put(pending, i, change, false); err != nil {
			t.Fatal(err)
		}
	}
	putTestMap(t, install, name, custom)
	if err := install.recover(); err == nil || !strings.Contains(err.Error(), name+" changed outside the launcher") {
		t.Fatalf("expected the external map conflict, got %v", err)
	}
	archive := retiredRailwayMapDir + hash + "/" + filepath.Base(name)
	if err := verifyFile(install.destination(archive), hash); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(name), digest(custom)); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(ownershipName), changes[len(changes)-1].After); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(install.destination(name)); err != nil {
		t.Fatal(err)
	}
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(name), hash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination(archive)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the redundant archive should be removed once the exact map is restored: %v", err)
	}
}

func writePendingTestTransaction(t *testing.T, install installation, changes []fileChange) string {
	t.Helper()
	pending := filepath.Join(install.dataDir, "pending")
	if err := os.Mkdir(pending, 0700); err != nil {
		t.Fatal(err)
	}
	for i, change := range changes {
		if err := install.prepare(pending, i, change); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeJSON(filepath.Join(pending, "changes.json"), changes); err != nil {
		t.Fatal(err)
	}
	return pending
}

func testTitanFile(t *testing.T, catalog modCatalog) managedFile {
	t.Helper()
	for _, file := range catalog.files {
		if file.modID == titanID {
			return file
		}
	}
	t.Fatal("missing Titan Canyon fixture")
	return managedFile{}
}
