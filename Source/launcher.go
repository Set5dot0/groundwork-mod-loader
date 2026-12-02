package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const launcherVersion = "0.2.61"

type Mod struct {
	ID          string
	Name        string
	Version     string
	Description string
	Requires    []string
	Available   bool
}

type Launcher struct {
	GameDir  string
	Mods     []Mod
	Selected []string

	catalog      modCatalog
	bundleDir    string
	settingsPath string
}

type launcherSettings struct {
	GameDir  string   `json:"gameDir"`
	Selected []string `json:"selected"`
}

func OpenLauncher() (*Launcher, error) {
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	bundleDir := filepath.Dir(program)
	catalog, err := openCatalog(filepath.Join(bundleDir, "Mods"))
	if err != nil {
		return nil, fmt.Errorf("keep the Mods folder next to Groundwork Mod Launcher.exe: %w", err)
	}
	settingsDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	launcher := &Launcher{
		catalog:      catalog,
		bundleDir:    bundleDir,
		settingsPath: filepath.Join(settingsDir, "SetAName", "GroundworkModLauncher", "settings.json"),
		Mods: []Mod{
			{ID: menuID, Name: "Menu Map Selector", Version: "0.3.4", Description: "Choose custom maps from the New Game menu.", Available: true},
			{ID: titanID, Name: "Titan Canyon", Version: "0.36", Description: "Prospect a canyon with crater ponds and muddy roads.", Requires: []string{menuID}, Available: true},
			{ID: railID, Name: "Railway Shuttle (WIP)", Version: "0.2.11", Description: "Drive No. 17 on the loading loop or quarry tracks with automatic steam audio.", Requires: []string{menuID}, Available: true},
			{ID: slotsID, Name: "Paydirt Slots", Version: "0.1.17", Description: "Buy a playable slot cabinet at the machine dealer.", Available: true},
			{ID: coupeID, Name: "Orange Lambo", Version: "0.1.27", Description: "Buy and drive the orange sports car in a regular single-player campaign.", Available: true},
			{ID: tankerID, Name: "Ready-Set-Gas Semi", Version: "0.3.19", Description: "Refuel from the cab beside this 25,000 L trailer.", Available: true},
			{ID: dumpID, Name: "Quarry Side Dump", Version: "0.1.23", Description: "Haul 50 m³ from the Material Factory and tip the bed to the left.", Available: true},
			{ID: hopperID, Name: "Quarry Hopper", Version: "0.1.5", Description: "Haul 42 m³ from the Material Factory and slide the bottom gate open while driving.", Available: true},
		},
	}
	var settings launcherSettings
	if err := readJSON(launcher.settingsPath, &settings); err == nil {
		launcher.Selected = slices.DeleteFunc(settings.Selected, func(id string) bool { return id == silverID })
		if dir, err := validGameDir(settings.GameDir); err == nil {
			launcher.GameDir = dir
		}
	}
	if launcher.GameDir == "" {
		launcher.GameDir = launcher.DetectGameDir()
	}
	return launcher, nil
}

func validGameDir(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("choose your Groundwork Simulator folder")
	}
	path = strings.Trim(strings.TrimSpace(path), "\"")
	if strings.EqualFold(filepath.Base(path), "game.exe") {
		path = filepath.Dir(path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(filepath.Join(absolute, "game.exe"))
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("game.exe was not found in %s", absolute)
	}
	return absolute, nil
}

func (launcher *Launcher) SetGameDir(path string) error {
	dir, err := validGameDir(path)
	if err != nil {
		return err
	}
	launcher.GameDir = dir
	return nil
}

func (launcher *Launcher) saveSettings() error {
	if launcher.settingsPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(launcher.settingsPath), 0700); err != nil {
		return err
	}
	settings := launcherSettings{GameDir: launcher.GameDir, Selected: launcher.Selected}
	return writeJSON(launcher.settingsPath, &settings)
}

func (launcher *Launcher) Apply(selected []string) error {
	if err := launcher.apply(selected); err != nil {
		return err
	}
	launcher.Selected = slices.Clone(selected)
	if err := launcher.saveSettings(); err != nil {
		return fmt.Errorf("mods were applied, but the launcher could not save your selection: %w", err)
	}
	return nil
}

func (launcher *Launcher) Play() error {
	dir, err := validGameDir(launcher.GameDir)
	if err != nil {
		return err
	}
	if err := ensureGameClosed(dir); err != nil {
		return err
	}
	if steam := findSteamApp(dir); steam != "" {
		return startGameCommand(exec.Command(steam, "-applaunch", "5306540"))
	}
	game := exec.Command(filepath.Join(dir, "game.exe"))
	game.Dir = dir
	return startGameCommand(game)
}

func (launcher *Launcher) PlayVanilla() error {
	if err := launcher.apply(nil); err != nil {
		return err
	}
	return launcher.Play()
}

func (launcher *Launcher) OpenSaveEditor() error {
	path := filepath.Join(launcher.bundleDir, "Tools", "Save Editor", "Groundwork_Save_Editor.exe")
	const editorHash = "c45960d80195d9b0eacbf6b6c41d55a36bbccb307d2e913add74603bd7275581"
	if err := verifyFile(path, editorHash); err != nil {
		return fmt.Errorf("keep the Tools folder next to the launcher: %w", err)
	}
	command := exec.Command(path)
	command.Dir = filepath.Dir(path)
	return startGameCommand(command)
}

func startGameCommand(command *exec.Cmd) error {
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return placeFile(path, func(file *os.File) error {
		_, err := file.Write(data)
		return err
	})
}

// placeFile fully writes and flushes a sibling file before replacing its destination.
func placeFile(path string, write func(*os.File) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".groundwork-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := write(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return moveReplace(file.Name(), path)
}

func copyToFile(source string, output *os.File) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	_, err = io.Copy(output, input)
	return err
}

func copyFile(source, destination string) error {
	return placeFile(destination, func(file *os.File) error {
		return copyToFile(source, file)
	})
}

func currentHash(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("expected a regular file at %s", path)
	}
	return fileDigest(path)
}
