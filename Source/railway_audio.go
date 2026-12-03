package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const railwayAudioDir = "Railway_Sound/"
const railwayAudioWorkerPath = railwayAudioDir + "RailwaySound.exe"

type railwayAudioConfig struct {
	Volume          float64           `json:"volume"`
	WhistleKey      string            `json:"whistle_key"`
	Profiles        map[string]uint32 `json:"profiles"`
	AssetsDirectory string            `json:"assets_dir,omitempty"`
}

func validRailwayWhistleKey(key string) bool {
	if len(key) != 1 {
		return false
	}
	return (key[0] >= '0' && key[0] <= '9') || (key[0] >= 'A' && key[0] <= 'Z') ||
		(key[0] >= 'a' && key[0] <= 'z')
}

func updateRailwayAudioConfig(path string, file managedFile, before string) (fileChange, error) {
	const limit = 65536
	stream, err := os.Open(path)
	if err != nil {
		return fileChange{}, err
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil {
		return fileChange{}, err
	}
	var custom struct {
		Volume          *float64          `json:"volume"`
		WhistleKey      string            `json:"whistle_key"`
		Profiles        map[string]uint32 `json:"profiles"`
		AssetsDirectory string            `json:"assets_dir"`
	}
	invalid := fmt.Errorf("Railway Sound settings in %s are invalid. Repair or rename this file before enabling Railway Shuttle", file.name)
	if len(data) > limit || json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &custom) != nil ||
		len(custom.Profiles) == 0 || (custom.Volume != nil && (*custom.Volume < 0 || *custom.Volume > 1)) ||
		(custom.WhistleKey != "" && !validRailwayWhistleKey(custom.WhistleKey)) {
		return fileChange{}, invalid
	}
	seen := make(map[string]bool, len(custom.Profiles))
	for hash, offset := range custom.Profiles {
		key := strings.ToLower(hash)
		if hash == "" || !validDigestOrEmpty(hash) || offset == 0 || offset > 0x7fff0000 || seen[key] {
			return fileChange{}, invalid
		}
		seen[key] = true
	}
	var current railwayAudioConfig
	if err := json.Unmarshal(file.data, &current); err != nil {
		return fileChange{}, err
	}
	if custom.Volume != nil {
		current.Volume = *custom.Volume
	}
	if custom.WhistleKey != "" {
		current.WhistleKey = custom.WhistleKey
	}
	current.AssetsDirectory = custom.AssetsDirectory
	updated, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return fileChange{}, err
	}
	return fileChange{Name: file.name, Before: before, After: digest(updated), data: updated}, nil
}

// The audio bridge extends each known railway executable. Keeping its original
// recipe makes v0.2.0 installations reversible and upgradeable.
func (catalog *modCatalog) openRailwayAudio(modsDir string, railway, quarry modArchive, railParents map[string]profile) error {
	dir := filepath.Join(modsDir, "RailwayAudio")
	manifestPath := filepath.Join(dir, "profiles.json")
	if err := verifyFile(manifestPath, railwayAudioManifestSHA256); err != nil {
		return fmt.Errorf("verify the automatic railway sound profiles: %w", err)
	}
	var manifest nativeManifest
	if err := readJSON(manifestPath, &manifest); err != nil {
		return err
	}
	quarryAudio, err := readNative(quarry, "railway-audio.json")
	if err != nil {
		return err
	}
	manifest.Variants = append(manifest.Variants, quarryAudio.Variants...)
	for hash, key := range catalog.railwayProfileKeys() {
		railParents[hash] = key
	}
	config, err := catalog.registerRailwayAudioProfiles(manifest, railParents)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	worker, err := os.ReadFile(filepath.Join(dir, "RailwaySound.exe"))
	if err == nil && digest(worker) != railwayAudioWorkerSHA256 {
		err = fmt.Errorf("RailwaySound.exe failed the integrity check")
	}
	if err != nil {
		catalog.railwayAudioWorkerErr = err
		worker = nil
	}
	catalog.files = append(catalog.files,
		managedFile{railID, railwayAudioWorkerPath, railwayAudioWorkerSHA256, worker},
		managedFile{railID, railwayAudioDir + "RailwaySound.json", digest(data), data},
	)
	for _, sound := range []string{
		"brake.wav", "exhaust_chuff.wav", "exhaust_chuff_2.wav", "exhaust_chuff_3.wav", "exhaust_chuff_4.wav",
		"exhaust_drift.wav", "rail_clack.wav", "rolling_loop.wav", "steam_idle.wav", "whistle.wav",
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

func (catalog modCatalog) railwayProfileKeys() map[string]profile {
	pending := make(map[string]profile)
	for key, hash := range catalog.profiles {
		if key.railway {
			pending[hash] = key
		}
	}
	return pending
}

func (catalog *modCatalog) registerRailwayAudioProfiles(manifest nativeManifest, pending map[string]profile) (railwayAudioConfig, error) {
	config := railwayAudioConfig{Volume: 0.85, WhistleKey: "0", Profiles: make(map[string]uint32)}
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
		// Old and current Railway builds can share a checkbox selection.
		// Retain both recipes and select the one built from the current parent.
		if catalog.profiles[key] == patch.inputHash {
			catalog.profiles[key] = patch.outputHash
		}
		config.Profiles[patch.outputHash] = variant.SoundRVA
		delete(pending, variant.InputSHA256)
	}
	if len(pending) != 0 || len(config.Profiles) == 0 {
		return railwayAudioConfig{}, fmt.Errorf("automatic railway sound profiles are incomplete")
	}
	return config, nil
}
