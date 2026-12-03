package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// Set these two variables to test the packaged assets against a local copy of
// the exact supported Windows game. The installer only writes to t.TempDir().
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
