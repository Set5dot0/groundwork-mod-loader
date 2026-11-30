package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

const installDirName = ".groundwork-mod-launcher"

type fileChange struct {
	Name   string `json:"name"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type installation struct {
	root    string
	dataDir string
	catalog modCatalog
}

func (launcher *Launcher) apply(selected []string) error {
	root, err := validGameDir(launcher.GameDir)
	if err != nil {
		return err
	}
	if err := ensureGameClosed(root); err != nil {
		return err
	}
	install := installation{root: root, dataDir: filepath.Join(root, installDirName), catalog: launcher.catalog}
	if err := os.MkdirAll(install.dataDir, 0700); err != nil {
		return fmt.Errorf("write access is needed in the game folder: %w", err)
	}
	unlock, err := lockInstall(filepath.Join(install.dataDir, "lock"))
	if err != nil {
		return fmt.Errorf("lock the game folder for changes: %w", err)
	}
	defer unlock()
	if err := install.recover(); err != nil {
		return fmt.Errorf("recover the previous mod change: %w", err)
	}
	rail := slices.Contains(selected, railID)
	titan := slices.Contains(selected, titanID)
	menu := rail || titan || slices.Contains(selected, menuID)
	changes, err := install.plan(menu, rail, titan)
	if err != nil || len(changes) == 0 {
		return err
	}
	return install.execute(changes)
}

func (install installation) plan(menu, rail, titan bool) ([]fileChange, error) {
	var changes []fileChange
	active, err := currentHash(install.destination("game.exe"))
	if err != nil {
		return nil, err
	}
	if active != stockHash && active != menuHash && active != railHash {
		return nil, fmt.Errorf("this game.exe does not match a supported Groundwork Simulator 0.1.4.7 build. If it was changed outside the launcher, restore it or verify the game through Steam and try again")
	}
	desired := stockHash
	if menu {
		desired = menuHash
	}
	if rail {
		desired = railHash
	}
	for _, file := range install.catalog.maps {
		want := (file.modID == titanID && titan) || (file.modID == railID && rail)
		before, err := currentHash(install.destination(file.name))
		if err != nil {
			return nil, err
		}
		if before != "" && before != file.hash {
			if want {
				return nil, fmt.Errorf("a different file already uses the name %s in assets\\maps. Move or rename it before enabling this mod", file.name)
			}
			continue
		}
		var after string
		if want {
			after = file.hash
		}
		if before != after {
			changes = append(changes, fileChange{Name: file.name, Before: before, After: after})
		}
	}
	if active != desired {
		changes = append(changes, fileChange{Name: "game.exe", Before: active, After: desired})
	}
	return changes, nil
}

func (install installation) destination(name string) string {
	if name == "game.exe" {
		return filepath.Join(install.root, name)
	}
	return filepath.Join(install.root, "assets", "maps", name)
}

func (install installation) recover() error {
	pending := filepath.Join(install.dataDir, "pending")
	var changes []fileChange
	if err := readJSON(filepath.Join(pending, "changes.json"), &changes); err != nil {
		if _, statErr := os.Stat(pending); errors.Is(statErr, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, change := range changes {
		if !install.validChange(change) {
			return fmt.Errorf("invalid file in saved mod transaction")
		}
	}
	for i := len(changes) - 1; i >= 0; i-- {
		if err := install.put(pending, i, changes[i], true); err != nil {
			return err
		}
	}
	return finishTransaction(pending)
}

func (install installation) validChange(change fileChange) bool {
	if change.Name == "game.exe" {
		h := []string{stockHash, menuHash, railHash}
		return slices.Contains(h, change.Before) && slices.Contains(h, change.After)
	}
	for _, file := range install.catalog.maps {
		if change.Name == file.name {
			return (change.Before == "" || change.Before == file.hash) &&
				(change.After == "" || change.After == file.hash)
		}
	}
	return false
}

func (install installation) execute(changes []fileChange) error {
	staged, err := os.MkdirTemp(install.dataDir, "stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	for i, change := range changes {
		if err := install.prepare(staged, i, change); err != nil {
			return fmt.Errorf("prepare %s: %w", change.Name, err)
		}
	}
	if err := writeJSON(filepath.Join(staged, "changes.json"), &changes); err != nil {
		return err
	}
	if err := ensureGameClosed(install.root); err != nil {
		return err
	}
	pending := filepath.Join(install.dataDir, "pending")
	if err := os.Rename(staged, pending); err != nil {
		return err
	}
	for i, change := range changes {
		if err := install.put(pending, i, change, false); err != nil {
			rollback := install.recover()
			return errors.Join(fmt.Errorf("change %s: %w", change.Name, err), rollback)
		}
	}
	return finishTransaction(pending)
}

func finishTransaction(pending string) error {
	finished, err := os.MkdirTemp(filepath.Dir(pending), "complete-")
	if err != nil {
		return err
	}
	if err := os.Rename(pending, filepath.Join(finished, "transaction")); err != nil {
		os.Remove(finished)
		return err
	}
	os.RemoveAll(finished)
	return nil
}

func (install installation) prepare(staged string, index int, change fileChange) error {
	target := install.destination(change.Name)
	if change.Before != "" {
		before := changeBlob(staged, index, true)
		if err := copyFile(target, before); err != nil {
			return err
		}
		if err := verifyFile(before, change.Before); err != nil {
			return err
		}
	}
	if change.After == "" {
		return nil
	}
	after := changeBlob(staged, index, false)
	if change.Name == "game.exe" {
		return install.buildExecutable(change, changeBlob(staged, index, true), after)
	}
	for _, file := range install.catalog.maps {
		if file.name == change.Name {
			return placeFile(after, func(output *os.File) error {
				_, err := output.Write(file.data)
				return err
			})
		}
	}
	return fmt.Errorf("missing packaged map")
}

func (install installation) buildExecutable(change fileChange, before, after string) error {
	stock := filepath.Join(install.dataDir, "original-0.1.4.7.exe.bak")
	if err := verifyFile(stock, stockHash); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("verify the launcher backup: %w", err)
		}
		if change.Before == stockHash {
			if err := copyFile(before, stock); err != nil {
				return err
			}
		} else {
			patch := install.catalog.menu
			if change.Before == railHash {
				patch = install.catalog.railway
			}
			rebuilt := after + ".stock"
			if err := patch.transform(before, rebuilt, true); err != nil {
				return err
			}
			if err := moveReplace(rebuilt, stock); err != nil {
				return err
			}
		}
	}
	switch change.After {
	case stockHash:
		return copyFile(stock, after)
	case menuHash:
		return install.catalog.menu.transform(stock, after, false)
	case railHash:
		return install.catalog.railway.transform(stock, after, false)
	default:
		return fmt.Errorf("unsupported executable target")
	}
}

func changeBlob(stage string, index int, before bool) string {
	state := "after-"
	if before {
		state = "before-"
	}
	return filepath.Join(stage, state+strconv.Itoa(index))
}

func verifyFile(path, expected string) error {
	hash, err := fileDigest(path)
	if err != nil {
		return err
	}
	if hash != expected {
		return fmt.Errorf("integrity check failed for %s", filepath.Base(path))
	}
	return nil
}

func (install installation) put(stage string, index int, change fileChange, rollback bool) error {
	expected, desired := change.Before, change.After
	if rollback {
		expected, desired = desired, expected
	}
	path := install.destination(change.Name)
	active, err := currentHash(path)
	if err != nil {
		return err
	}
	if active == desired {
		return nil
	}
	if active != expected {
		return fmt.Errorf("%s changed outside the launcher", change.Name)
	}
	if desired == "" {
		return os.Remove(path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	blob := changeBlob(stage, index, rollback)
	if err := verifyFile(blob, desired); err != nil {
		return err
	}
	return copyFile(blob, path)
}
