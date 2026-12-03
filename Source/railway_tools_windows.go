package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
)

// Use the copy beside the launcher so a waiting companion never locks the
// installed worker during Apply or Play Vanilla. The game path also scopes
// detection to the selected Steam installation.
func (launcher *Launcher) startRailwaySoundWatcher() error {
	if !slices.Contains(launcher.Selected, railID) {
		return nil
	}
	helper := filepath.Join(launcher.bundleDir, "Mods", "RailwayAudio", "RailwaySound.exe")
	if err := verifyFile(helper, railwayAudioWorkerSHA256); err != nil {
		return err
	}
	dir, err := validGameDir(launcher.GameDir)
	if err != nil {
		return err
	}
	cmd := exec.Command(helper, "--wait", filepath.Join(dir, "game.exe"))
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return startGameCommand(cmd)
}

func railwayMapCommand(ctx context.Context, helper, maps, delta string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
	return cmd
}
