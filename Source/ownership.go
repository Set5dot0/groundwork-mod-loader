package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ownershipName = installDirName + "/ownership.json"

type installOwnership struct {
	Version       int               `json:"version"`
	GameSHA256    string            `json:"gameSha256"`
	Owned         map[string]string `json:"owned"`
	CommunityMaps map[string]string `json:"communityMaps,omitempty"`
	UsesCoupe     bool              `json:"usesCoupe"`
	UsesPaydirt   bool              `json:"usesPaydirt"`
	UsesTanker    bool              `json:"usesTanker"`
}

func managedMapPath(name string) bool {
	return strings.HasPrefix(name, "assets/maps/") && strings.HasSuffix(name, ".groundwork-simulator-map") &&
		filepath.IsLocal(name) && filepath.ToSlash(filepath.Clean(name)) == name && !strings.Contains(name, `\`)
}

func (install installation) loadOwnership() (installOwnership, string, error) {
	path := install.destination(ownershipName)
	before, err := currentHash(path)
	if err != nil {
		return installOwnership{}, "", fmt.Errorf("check launcher file ownership: %w", err)
	}
	if before == "" {
		return installOwnership{Version: 1, Owned: make(map[string]string), CommunityMaps: make(map[string]string)}, "", nil
	}
	var state installOwnership
	if err := readJSON(path, &state); err != nil {
		return installOwnership{}, "", fmt.Errorf("read launcher file ownership: %w", err)
	}
	if state.Version != 1 || state.Owned == nil || state.GameSHA256 == "" || !validDigestOrEmpty(state.GameSHA256) {
		return installOwnership{}, "", fmt.Errorf("invalid launcher file ownership record")
	}
	for name, hash := range state.Owned {
		if !managedMapPath(name) || hash == "" || !validDigestOrEmpty(hash) {
			return installOwnership{}, "", fmt.Errorf("invalid launcher map ownership for %s", name)
		}
	}
	if state.CommunityMaps == nil {
		state.CommunityMaps = make(map[string]string)
	}
	for name, hash := range state.CommunityMaps {
		if !communityMapPath(name) || hash == "" || !validDigestOrEmpty(hash) {
			return installOwnership{}, "", fmt.Errorf("invalid community map ownership for %s", name)
		}
	}
	return state, before, nil
}

func (state installOwnership) change(before, desired string, key profile) (fileChange, error) {
	state.GameSHA256 = desired
	state.UsesCoupe = key.coupe
	state.UsesPaydirt = key.slots
	state.UsesTanker = key.tanker
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fileChange{}, err
	}
	return fileChange{Name: ownershipName, Before: before, After: digest(data), data: data}, nil
}

type standaloneCompanions struct {
	files      map[string]bool
	unverified bool
}

func (companions standaloneCompanions) protects(name string) bool {
	return companions.unverified || companions.files[name]
}

func (install installation) standaloneCompanions(modID, directory, product string) standaloneCompanions {
	var state struct {
		Product      string
		Format       int
		InputSHA256  string
		OutputSHA256 string
		SupportFiles []struct {
			File   string
			SHA256 string
		}
	}
	err := readJSON(install.destination(directory+"install.json"), &state)
	if errors.Is(err, os.ErrNotExist) {
		return standaloneCompanions{}
	}
	unverified := standaloneCompanions{unverified: true}
	currentBuild := (state.InputSHA256 == stockHash || state.InputSHA256 == menuHash) && install.catalog.knows(state.OutputSHA256)
	previousBuild := (state.InputSHA256 == previousGameStockSHA256 || state.InputSHA256 == previousGameMenuSHA256 ||
		state.InputSHA256 == steam0149StockSHA256 || state.InputSHA256 == steam0149MenuSHA256) && previousGameHashes[state.OutputSHA256]
	if err != nil || state.Product != product || state.Format != 1 ||
		(!currentBuild && !previousBuild) ||
		len(state.SupportFiles) == 0 {
		return unverified
	}
	files := make(map[string]bool, len(state.SupportFiles))
	for _, companion := range state.SupportFiles {
		name := directory + companion.File
		found := false
		for _, file := range install.catalog.files {
			if file.modID == modID && file.name == name && managedFileMatches(file, companion.SHA256) {
				found = true
				break
			}
		}
		if !found || files[name] {
			return unverified
		}
		files[name] = true
	}
	return standaloneCompanions{files: files}
}
