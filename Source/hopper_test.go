package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// Set these two variables to test the packaged assets against a local copy of
// the exact 0.1.4.8 Windows game. The installer only writes to t.TempDir().
func TestHopperInstallRoundTrip(t *testing.T) {
	stock, mods := os.Getenv("HOPPER_TEST_STOCK"), os.Getenv("HOPPER_TEST_MODS")
	if stock == "" || mods == "" {
		t.Skip("requires HOPPER_TEST_STOCK and HOPPER_TEST_MODS")
	}
	catalog, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	game := t.TempDir()
	exe := filepath.Join(game, "game.exe")
	if err := copyFile(stock, exe); err != nil {
		t.Fatal(err)
	}
	launcher := Launcher{GameDir: game, catalog: catalog}
	apply := func(want profile, selection ...string) {
		t.Helper()
		if err := launcher.Apply(selection); err != nil {
			t.Fatalf("apply %v: %v", selection, err)
		}
		if err := verifyFile(exe, catalog.profiles[want]); err != nil {
			t.Fatal(err)
		}
	}
	apply(profile{dump: true, tanker: true}, dumpID, tankerID)
	apply(profile{hopper: true}, hopperID)
	apply(profile{hopper: true}, hopperID)
	apply(profile{tanker: true, hopper: true}, tankerID, hopperID)
	apply(profile{tanker: true, dump: true, hopper: true}, tankerID, dumpID, hopperID)
	apply(profile{menu: true, hopper: true}, menuID, hopperID)
	apply(profile{menu: true, hopper: true}, menuID, titanID, hopperID)
	apply(profile{dump: true}, dumpID)
	apply(profile{menu: true, dump: true}, menuID, dumpID)
	apply(profile{dump: true, hopper: true}, dumpID, hopperID)
	apply(profile{menu: true, dump: true, hopper: true}, menuID, titanID, dumpID, hopperID)
	apply(profile{hopper: true}, hopperID)
	apply(profile{dump: true, tanker: true}, dumpID, tankerID)
	apply(profile{})
}

// Build each previous installation using that version's published archive.
// Upgrade fixture directories intentionally omit any original-EXE backup.
func TestHopperUpgrade(t *testing.T) {
	stock, mods := os.Getenv("HOPPER_TEST_STOCK"), os.Getenv("HOPPER_TEST_MODS")
	if stock == "" || mods == "" {
		t.Skip("requires HOPPER_TEST_STOCK and HOPPER_TEST_MODS")
	}
	updated, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []struct{ name, setting, checksum string }{
		{"0.1.0", "HOPPER_TEST_V010", "28570b0db30ca4688660d44ab396043a0823c5516966f0119e174b5f05101070"},
		{"0.1.1", "HOPPER_TEST_V011", "e2c1ef6103130e8e84fc8152f961ac1e0f48b5ed678dc0b4dda252254c55953a"},
		{"0.1.2", "HOPPER_TEST_V012", "e5a2542d6b8ffb07f8a29fd874ccaddc61bb4aca69eb405b36470d7eb70c100e"},
		{"0.1.3", "HOPPER_TEST_V013", "2e456fdb3e23bf1d35e905625ccd54320809f5aa319ce8c65701d64820aec436"},
		{"0.1.4", "HOPPER_TEST_V014", "8a8b6296010f60e81974f2de82c1d2bc01912db58c80c9d16e52c0e229e680c0"},
	} {
		t.Run(version.name, func(t *testing.T) {
			path := os.Getenv(version.setting)
			if path == "" {
				t.Skip("requires " + version.setting)
			}
			archive, err := openModArchive(filepath.Dir(path), filepath.Base(path), version.checksum)
			if err != nil {
				t.Fatal(err)
			}
			oldManifest, err := readNative(archive, "Quarry_Hopper_Patch.json")
			if err != nil {
				t.Fatal(err)
			}
			testTrailerUpgrade(t, stock, updated, archive, oldManifest, profile{hopper: true}, hopperID)
		})
	}
	t.Run("published-side-dump", func(t *testing.T) {
		archive, err := openModArchive(mods, "sidedump.zip", sideDumpChecksum)
		if err != nil {
			t.Fatal(err)
		}
		manifest, err := readNative(archive, "Quarry_Side_Dump_Patch.json")
		if err != nil {
			t.Fatal(err)
		}
		testTrailerUpgrade(t, stock, updated, archive, manifest, profile{dump: true}, dumpID)
	})
}

func testTrailerUpgrade(t *testing.T, stock string, updated modCatalog, archive modArchive, oldManifest nativeManifest, product profile, id string) {
	t.Helper()
	old := modCatalog{patches: map[string]binaryPatch{menuHash: updated.patches[menuHash]}, profiles: make(map[profile]string)}
	if err := old.addProfiles(oldManifest, []modArchive{archive}, product); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stock", "selector"} {
		t.Run(name, func(t *testing.T) {
			key := product
			key.menu = name == "selector"
			selection := []string{id}
			if key.menu {
				selection = append(selection, menuID)
			}
			dir := t.TempDir()
			exe := filepath.Join(dir, "game.exe")
			previousHash := old.profiles[key]
			updateHash := updated.profiles[key]
			if updateHash == previousHash || !updated.knows(previousHash) {
				t.Fatal("updated profile must differ from, and be able to recover, previous version")
			}
			if err := old.realize(stock, exe, previousHash); err != nil {
				t.Fatal(err)
			}
			launcher := Launcher{GameDir: dir, catalog: updated}
			for attempt := 0; attempt < 2; attempt++ {
				if err := launcher.Apply(selection); err != nil {
					t.Fatal(err)
				}
				if err := verifyFile(exe, updateHash); err != nil {
					t.Fatal(err)
				}
			}
			if err := launcher.Apply(nil); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(exe, stockHash); err != nil {
				t.Fatal(err)
			}
			// The verified stock file can now be used by the former launcher.
			if err := old.realize(exe, filepath.Join(dir, "downgraded.exe"), previousHash); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A previously installed sound-enabled game and its non-audio parent are
// both needed to restore stock when the player has no executable backup.
func TestQuarryRailwayProfileRecovery(t *testing.T) {
	mods := os.Getenv("HOPPER_TEST_MODS")
	if mods == "" {
		t.Skip("requires HOPPER_TEST_MODS")
	}
	catalog, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	var old nativeManifest
	if err := readJSON(filepath.Join(mods, "RailwayAudio", "profiles.json"), &old); err != nil {
		t.Fatal(err)
	}
	for _, variant := range old.Variants {
		oldAudio, exists := catalog.patches[variant.OutputSHA256]
		if !exists || oldAudio.inputHash != variant.InputSHA256 || !catalog.knows(oldAudio.inputHash) {
			t.Fatalf("lost the published sound recovery chain for %s", variant.OutputSHA256)
		}
	}
	for _, file := range catalog.files {
		if file.name != railwayAudioDir+"RailwaySound.json" {
			continue
		}
		var config railwayAudioConfig
		if err := json.Unmarshal(file.data, &config); err != nil {
			t.Fatal(err)
		}
		for key, hash := range catalog.profiles {
			if key.railway && config.Profiles[hash] == 0 {
				t.Fatalf("selected railway profile %s has no sound address", hash)
			}
		}
		if !managedFileMatches(file, "3f0e07dac3de963d4283104c50457c92d41c2c1b4ca5698daae831b3b8a36eb4") {
			t.Fatal("previous public sound settings are not recognized")
		}
		custom := railwayAudioConfig{
			Volume: 0.34, WhistleKey: "G", AssetsDirectory: "custom-sounds",
			Profiles: map[string]uint32{old.Variants[0].OutputSHA256: old.Variants[0].SoundRVA},
		}
		path := filepath.Join(t.TempDir(), "RailwaySound.json")
		if err := writeJSON(path, custom); err != nil {
			t.Fatal(err)
		}
		before, err := fileDigest(path)
		if err != nil {
			t.Fatal(err)
		}
		change, err := updateRailwayAudioConfig(path, file, before)
		if err != nil {
			t.Fatal(err)
		}
		var updated railwayAudioConfig
		if err := json.Unmarshal(change.data, &updated); err != nil {
			t.Fatal(err)
		}
		if updated.Volume != custom.Volume || updated.WhistleKey != custom.WhistleKey ||
			updated.AssetsDirectory != custom.AssetsDirectory || !maps.Equal(updated.Profiles, config.Profiles) {
			t.Fatal("sound preferences or new profile addresses were lost during upgrade")
		}
		return
	}
	t.Fatal("missing railway sound settings")
}
