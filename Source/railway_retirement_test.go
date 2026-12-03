package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func retirementFixture(t *testing.T, owned map[string]string) installation {
	t.Helper()
	root := t.TempDir()
	game := []byte("unchanged launcher game profile")
	active := digest(game)
	install := installation{
		root:    root,
		dataDir: filepath.Join(root, installDirName),
		catalog: modCatalog{
			profiles: map[profile]string{{}: active},
			patches:  map[string]binaryPatch{active: {}},
		},
	}
	if err := os.MkdirAll(install.dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(install.destination("game.exe"), game, 0600); err != nil {
		t.Fatal(err)
	}
	state := installOwnership{Version: 1, GameSHA256: active, Owned: owned}
	if err := writeJSON(install.destination(ownershipName), state); err != nil {
		t.Fatal(err)
	}
	return install
}

func putTestMap(t *testing.T, install installation, name string, data []byte) {
	t.Helper()
	destination := install.destination(name)
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRetireOwnedRailwayMaps(t *testing.T) {
	owned := make(map[string]string)
	for _, name := range retiredRailwayMapNames {
		owned[name] = digest([]byte(name))
	}
	install := retirementFixture(t, owned)
	for _, name := range retiredRailwayMapNames {
		putTestMap(t, install, name, []byte(name))
	}
	putTestMap(t, install, "saves/old-railway-slot", []byte("old railway save"))
	changes, err := install.plan(profile{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := install.execute(changes); err != nil {
		t.Fatal(err)
	}
	for _, name := range retiredRailwayMapNames {
		if _, err := os.Stat(install.destination(name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("old visible map %s: %v", name, err)
		}
		backup := retiredRailwayMapDir + owned[name] + "/" + filepath.Base(name)
		if err := verifyFile(install.destination(backup), owned[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := verifyFile(install.destination("saves/old-railway-slot"), digest([]byte("old railway save"))); err != nil {
		t.Fatal(err)
	}
	putTestMap(t, install, railwayMainMapName, []byte(railwayMainMapName))
	if changes, err := install.plan(profile{}, nil); err != nil || len(changes) != 0 {
		t.Fatalf("reapply should preserve a manually restored map: %v, %d changes", err, len(changes))
	}
}

func TestRecoverInterruptedRailwayMapRetirement(t *testing.T) {
	const name = railwayMainMapName
	data := []byte("earlier map installed by this launcher")
	hash := digest(data)
	install := retirementFixture(t, map[string]string{name: hash, railwayLowMapName: hash})
	putTestMap(t, install, name, data)
	putTestMap(t, install, railwayLowMapName, []byte("user edited this map"))
	changes, err := install.plan(profile{}, nil)
	if err != nil || len(changes) != 4 || changes[2].Name != "game.exe" || changes[2].Before != changes[2].After {
		t.Fatalf("expected archive, removal, executable check and ownership update: %v, %d changes", err, len(changes))
	}
	pending := filepath.Join(install.dataDir, "pending")
	if err := os.Mkdir(pending, 0700); err != nil {
		t.Fatal(err)
	}
	for i, change := range changes {
		if !install.validChange(change) {
			t.Fatalf("transaction would reject %s", change.Name)
		}
		if err := install.prepare(pending, i, change); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeJSON(filepath.Join(pending, "changes.json"), changes); err != nil {
		t.Fatal(err)
	}
	for i := range changes[:2] {
		if err := install.put(pending, i, changes[i], false); err != nil {
			t.Fatal(err)
		}
	}
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(name), hash); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(railwayLowMapName), digest([]byte("user edited this map"))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination(changes[0].Name)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rollback did not remove the new archive: %v", err)
	}
}
