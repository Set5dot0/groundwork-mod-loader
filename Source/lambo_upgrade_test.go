package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLamboUpgradeWithoutStockBackup(t *testing.T) {
	stock := os.Getenv("HOPPER_TEST_STOCK")
	priorMods := os.Getenv("LAMBO_V075_MODS")
	latestMods := os.Getenv("HOPPER_TEST_MODS")
	if stock == "" || priorMods == "" || latestMods == "" {
		t.Skip("requires HOPPER_TEST_STOCK, LAMBO_V075_MODS and HOPPER_TEST_MODS")
	}
	const priorCoupeSHA = "ba2983fc14aa00946095b576c33be0d64986169ab47e8132881552e520101fcd"
	const selectorArchiveSHA = "ff9a503913de8f042287a26bb93fc95b674067b7f1b67b70de987d31f04171c8"
	priorCoupe, err := openModArchive(priorMods, "coupe.zip", priorCoupeSHA)
	if err != nil {
		t.Fatal(err)
	}
	selector, err := openModArchive(priorMods, "menu.zip", selectorArchiveSHA)
	if err != nil {
		t.Fatal(err)
	}
	menu, err := openMenu(selector)
	if err != nil {
		t.Fatal(err)
	}
	previous := modCatalog{patches: map[string]binaryPatch{menuHash: menu}, profiles: make(map[profile]string)}
	manifest, err := readNative(priorCoupe, "Campaign_Patch_Data.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := previous.addProfiles(manifest, []modArchive{priorCoupe}, profile{coupe: true}); err != nil {
		t.Fatal(err)
	}
	companions, err := addSupportFiles(priorCoupe, manifest, coupeID, "Orange_Road_Coupe")
	if err != nil {
		t.Fatal(err)
	}
	latest, err := openCatalog(latestMods)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct {
		name     string
		key      profile
		selected []string
	}{
		{"stock", profile{coupe: true}, []string{coupeID}},
		{"selector", profile{menu: true, coupe: true}, []string{menuID, coupeID}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			game := t.TempDir()
			executable := filepath.Join(game, "game.exe")
			priorHash, latestHash := previous.profiles[scenario.key], latest.profiles[scenario.key]
			if priorHash == latestHash || !latest.knows(priorHash) {
				t.Fatal("previous v0.2.75 Lambo was not registered for recovery")
			}
			if err := previous.realize(stock, executable, priorHash); err != nil {
				t.Fatal(err)
			}
			for _, file := range companions {
				path := filepath.Join(game, filepath.FromSlash(file.name))
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, file.data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := writeJSON(filepath.Join(game, "Orange_Road_Coupe", "install.json"), map[string]any{
				"Product": "SetAName.OrangeRoadCoupe.Campaign", "Format": 1,
				"InputSHA256": previous.patches[priorHash].inputHash, "OutputSHA256": priorHash,
				"SupportFiles": manifest.SupportFiles,
			}); err != nil {
				t.Fatal(err)
			}
			launcher := Launcher{GameDir: game, catalog: latest}
			if err := launcher.Apply(scenario.selected); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(executable, latestHash); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(game, installDirName, "original-0.1.4.9.exe.bak")); err != nil {
				t.Fatal(err)
			}
			if err := launcher.Apply(nil); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(executable, stockHash); err != nil {
				t.Fatal(err)
			}
			for _, file := range companions {
				if err := verifyFile(filepath.Join(game, filepath.FromSlash(file.name)), file.hash); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
