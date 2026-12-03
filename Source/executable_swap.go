package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func displacedExecutable(stage string, index int, rollback bool) string {
	prefix := "executable-replaced-"
	if rollback {
		prefix = "executable-reverted-"
	}
	return filepath.Join(stage, prefix+strconv.Itoa(index))
}

func supersededExecutable(stage string, index int) string {
	return filepath.Join(stage, "executable-superseded-"+strconv.Itoa(index))
}

// The launcher can recover a missing active path if an interrupted replacement
// left the actual executable in the pending journal.
func pendingExecutableSwap(root string) bool {
	stage := filepath.Join(root, installDirName, "pending")
	var changes []fileChange
	if err := readJSON(filepath.Join(stage, "changes.json"), &changes); err != nil {
		return false
	}
	for index, change := range changes {
		if change.Name != "game.exe" {
			continue
		}
		for _, rollback := range []bool{false, true} {
			displaced := displacedExecutable(stage, index, rollback)
			for _, path := range []string{displaced, displaced + ".restoring"} {
				if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
					return true
				}
			}
		}
	}
	return false
}

func (install installation) commitExecutable(stage string, index int, candidate, expected, desired string, rollback bool,
	replace func(source, destination, backup string) error) error {
	displaced := displacedExecutable(stage, index, rollback)
	replaceErr := replace(candidate, install.destination("game.exe"), displaced)
	if replaceErr == nil {
		if _, err := os.Stat(displaced); err != nil {
			return fmt.Errorf("check the replaced game.exe: %w", err)
		}
	}
	superseded, settleErr := install.settleExecutableSwap(stage, index, expected, desired, rollback)
	if superseded {
		replaceErr = errors.Join(replaceErr, errors.New("game.exe changed outside the launcher during replacement"))
	}
	return errors.Join(replaceErr, settleErr)
}

func (install installation) recoverExecutableSwap(stage string, index int, change fileChange) (bool, error) {
	if _, err := install.settleExecutableSwap(stage, index, change.Before, change.After, false); err != nil {
		return false, err
	}
	if _, err := install.settleExecutableSwap(stage, index, change.After, change.Before, true); err != nil {
		return false, err
	}
	_, err := os.Stat(supersededExecutable(stage, index))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (install installation) settleExecutableSwap(stage string, index int, expected, installed string, rollback bool) (bool, error) {
	displaced := displacedExecutable(stage, index, rollback)
	restoring := displaced + ".restoring"
	displacedHash, err := currentHash(displaced)
	if err != nil {
		return false, err
	}
	restoringHash, err := currentHash(restoring)
	if err != nil || displacedHash == "" && restoringHash == "" {
		return false, err
	}
	target := install.destination("game.exe")
	if displacedHash == expected && restoringHash == "" {
		// A platform error or interruption may have moved the incumbent to
		// the backup without installing the candidate.
		if err := restoreMissingExecutable(target, displaced); err != nil {
			return false, err
		}
		return false, removeIfPresent(displaced)
	}
	if err := placeFile(supersededExecutable(stage, index), func(*os.File) error { return nil }); err != nil {
		return false, err
	}

	active, err := currentHash(target)
	if err != nil {
		return true, err
	}
	if active == installed && restoringHash == "" && displacedHash != "" {
		// A second Steam rename may race this move. Save the actual file
		// moved aside, then prefer it if it differs from our candidate.
		if err := moveNoReplace(target, restoring); err != nil {
			return true, err
		}
		restoringHash, err = currentHash(restoring)
		if err != nil {
			return true, err
		}
	}
	restore := displaced
	if restoringHash != "" && (restoringHash != installed || displacedHash == "") {
		restore = restoring
	}
	if err := restoreMissingExecutable(target, restore); err != nil {
		return true, err
	}

	// If Steam changed the active name again, retain any displaced
	// external build outside the transaction before clearing the journal.
	if err := install.retainDisplacedExecutable(displaced, displacedHash, expected); err != nil {
		return true, err
	}
	return true, install.retainDisplacedExecutable(restoring, restoringHash, installed)
}

func restoreMissingExecutable(target, source string) error {
	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		err := moveNoReplace(source, target)
		if !errors.Is(err, os.ErrExist) {
			return err
		}
	} else if err != nil {
		return err
	}
	return nil
}

func (install installation) retainDisplacedExecutable(path, hash, disposable string) error {
	if hash == "" || hash == disposable {
		return removeIfPresent(path)
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	archive, err := os.MkdirTemp(install.dataDir, "external-executable-")
	if err != nil {
		return err
	}
	if err := moveNoReplace(path, filepath.Join(archive, "game.exe")); err != nil {
		os.Remove(archive)
		return err
	}
	return nil
}

func removeIfPresent(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
