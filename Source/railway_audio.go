package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const railwayAudioDir = "Railway_Sound/"

type railwayAudioConfig struct {
	Volume     float64           `json:"volume"`
	WhistleKey string            `json:"whistle_key"`
	Profiles   map[string]uint32 `json:"profiles"`
}

// The audio bridge extends each known railway executable. Keeping its original
// recipe makes v0.2.0 installations reversible and upgradeable.
func (catalog *modCatalog) openRailwayAudio(modsDir string, railway modArchive) error {
	dir := filepath.Join(modsDir, "RailwayAudio")
	manifestPath := filepath.Join(dir, "profiles.json")
	if err := verifyFile(manifestPath, railwayAudioManifestSHA256); err != nil {
		return fmt.Errorf("verify the automatic railway sound profiles: %w", err)
	}
	var manifest nativeManifest
	if err := readJSON(manifestPath, &manifest); err != nil {
		return err
	}
	config, err := catalog.registerRailwayAudioProfiles(manifest)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	worker, err := os.ReadFile(filepath.Join(dir, "RailwaySound.exe"))
	if err != nil {
		return err
	}
	if digest(worker) != railwayAudioWorkerSHA256 {
		return fmt.Errorf("automatic railway sound companion failed the integrity check")
	}
	catalog.files = append(catalog.files,
		managedFile{railID, railwayAudioDir + "RailwaySound.exe", railwayAudioWorkerSHA256, worker},
		managedFile{railID, railwayAudioDir + "RailwaySound.json", digest(data), data},
	)
	for _, sound := range []string{
		"brake.wav", "exhaust_chuff.wav", "rail_clack.wav", "rolling_loop.wav", "steam_idle.wav", "whistle.wav",
	} {
		path := "RailwaySounds/" + sound
		data, err := railway.read(path)
		if err != nil {
			return err
		}
		catalog.files = append(catalog.files, managedFile{railID, railwayAudioDir + path, digest(data), data})
	}
	return nil
}

func (catalog *modCatalog) registerRailwayAudioProfiles(manifest nativeManifest) (railwayAudioConfig, error) {
	config := railwayAudioConfig{Volume: 0.85, WhistleKey: "0", Profiles: make(map[string]uint32)}
	pending := make(map[string]profile)
	for key, hash := range catalog.profiles {
		if key.railway {
			pending[hash] = key
		}
	}
	for _, variant := range manifest.Variants {
		key, known := pending[variant.InputSHA256]
		base := catalog.patches[variant.InputSHA256]
		if !known || variant.InputSize != base.outputSize || variant.SoundRVA == 0 ||
			variant.SoundRVA > 0x7fff0000 || !validDigestOrEmpty(variant.OutputSHA256) ||
			variant.OutputSHA256 == "" || catalog.knows(variant.OutputSHA256) ||
			variant.AppendFile != "" || len(variant.ModelParts) != 0 {
			return railwayAudioConfig{}, fmt.Errorf("unexpected automatic railway sound profile %s", variant.InputSHA256)
		}
		patch, err := makeNativePatch(manifest, variant, nil)
		if err != nil {
			return railwayAudioConfig{}, err
		}
		catalog.patches[patch.outputHash] = patch
		catalog.profiles[key] = patch.outputHash
		config.Profiles[patch.outputHash] = variant.SoundRVA
		delete(pending, variant.InputSHA256)
	}
	if len(pending) != 0 || len(config.Profiles) == 0 {
		return railwayAudioConfig{}, fmt.Errorf("automatic railway sound profiles are incomplete")
	}
	return config, nil
}
