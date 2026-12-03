package main

// Linux helpers let the same file transaction code run in fixture tests.

import (
	"os"
	"syscall"
)

func moveReplace(source, destination string) error {
	return os.Rename(source, destination)
}

func moveNoReplace(source, destination string) error {
	if err := os.Link(source, destination); err != nil {
		return err
	}
	return os.Remove(source)
}

func replaceExecutableRetaining(source, destination, displaced string) error {
	// Preserve the actual incumbent in Linux fixtures as the Windows
	// ReplaceFileW backup does. Neither move may clobber a competing file.
	if err := moveNoReplace(destination, displaced); err != nil {
		return err
	}
	return moveNoReplace(source, destination)
}

func lockInstall(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, err
	}
	return func() { file.Close() }, nil
}

func ensureGameClosed(string) error { return nil }

func (launcher *Launcher) DetectGameDir() string { return "" }

func findSteamApp(string) string { return "" }
