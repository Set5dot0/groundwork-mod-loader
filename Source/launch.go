package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// The installation lock covers Apply and launch. On Windows the open
// executable also denies replacement by Steam until the game starts.
func startVerifiedGame(dir, expected string, before func()) error {
	if err := ensureGameClosed(dir); err != nil {
		return err
	}
	path := filepath.Join(dir, "game.exe")
	file, err := openExecutableForLaunch(path)
	if err != nil {
		return fmt.Errorf("keep game.exe available for launch: %w", err)
	}
	defer file.Close()
	actual, err := readerDigest(file)
	if err != nil {
		return fmt.Errorf("verify game.exe before launch: %w", err)
	}
	if actual != expected {
		return fmt.Errorf("game.exe changed after Apply. Apply your selection again before launching")
	}
	if before != nil {
		before()
	}
	if steam := findSteamApp(dir); steam != "" {
		if err := startGameCommand(exec.Command(steam, "-applaunch", "5306540")); err != nil {
			return err
		}
		return waitForSteamGame(dir)
	}
	game := exec.Command(path)
	game.Dir = dir
	return startGameCommand(game)
}
