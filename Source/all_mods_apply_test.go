package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPrepublishApplyAllAndRestore(t *testing.T) {
	sources := []string{os.Getenv("RAILWAY_OLD_STOCK"), os.Getenv("RAILWAY_NEW_STOCK")}
	helper := os.Getenv("RAILWAY_HOST_HELPER")
	if sources[0] == "" || sources[1] == "" || helper == "" {
		t.Fatal("map and helper fixtures must be specified")
	}
	original := railwayMapCommandForBuild
	t.Cleanup(func() { railwayMapCommandForBuild = original })
	railwayMapCommandForBuild = func(ctx context.Context, _ string, maps, delta string) *exec.Cmd {
		return exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
	}
	mapSpec := railwayMapByName(railwayEarthworkMapName)
	for _, source := range sources {
		data, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(digest(data)[:12], func(t *testing.T) {
			catalog, game, launcher := releaseInstallFixture(t)
			install := installation{root: game, dataDir: filepath.Join(game, installDirName), catalog: catalog}
			stockMap := install.destination("assets/maps/" + railwayStockMapName)
			if err := os.MkdirAll(filepath.Dir(stockMap), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(stockMap, data, 0644); err != nil {
				t.Fatal(err)
			}
			var manualMap managedFile
			for _, file := range catalog.files {
				if file.modID == titanID {
					manualMap = file
				}
				if file.name == railwayAudioDir+"RailwaySound.json" {
					configPath := install.destination(file.name)
					if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
						t.Fatal(err)
					}
					var config railwayAudioConfig
					if err := json.Unmarshal(file.data, &config); err != nil {
						t.Fatal(err)
					}
					config.Volume = 0.5
					config.WhistleKey = "J"
					config.AssetsDirectory = "custom-audio"
					config.Profiles = map[string]uint32{"3290f06ccbd4c0c6c096c732dd002f220f1da856ae0540c924dc3f8dafe54d4e": 1024}
					if err := writeJSON(configPath, config); err != nil {
						t.Fatal(err)
					}
				}
			}
			if manualMap.name == "" {
				t.Fatal("Titan Canyon asset missing")
			}
			if err := os.WriteFile(install.destination(manualMap.name), manualMap.data, 0644); err != nil {
				t.Fatal(err)
			}

			mods := []string{menuID, railID, titanID, slotsID, coupeID, tankerID, dumpID, hopperID}
			key, err := catalog.profileFor(mods)
			if err != nil {
				t.Fatal(err)
			}
			if err := launcher.Apply(mods); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(install.destination("game.exe"), catalog.profiles[key]); err != nil {
				t.Fatal(err)
			}
			generated, err := mapSpec.fileHash(install.destination(mapSpec.name))
			if err != nil || generated == "" {
				t.Fatalf("Earthwork map not installed: %v", err)
			}
			stock, _, err := install.loadOwnership()
			if err != nil || stock.Owned[mapSpec.name] != generated {
				t.Fatalf("expected owned Earthwork map: %v", err)
			}
			checkCustom := func() {
				var config railwayAudioConfig
				if err := readJSON(install.destination(railwayAudioDir+"RailwaySound.json"), &config); err != nil {
					t.Fatal(err)
				}
				if config.Volume != 0.5 || config.WhistleKey != "J" || config.AssetsDirectory != "custom-audio" {
					t.Fatalf("custom Railway Sound settings were lost: %+v", config)
				}
			}
			checkCustom()
			if err := launcher.Apply(mods); err != nil {
				t.Fatal(err)
			}
			if err := launcher.Apply(nil); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(install.destination("game.exe"), stockHash); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(stockMap, digest(data)); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(install.destination(manualMap.name), manualMap.hash); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(install.destination(mapSpec.name)); !os.IsNotExist(err) {
				t.Fatalf("launcher-owned Earthwork was not removed: %v", err)
			}
			checkCustom()
		})
	}
}
