package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

func openExecutableForLaunch(path string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil,
		syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func waitForSteamGame(dir string) error {
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	for {
		running, err := gameProcessPresent(dir, false)
		if err != nil {
			return err
		}
		if running {
			return nil
		}
		select {
		case <-timeout.C:
			return fmt.Errorf("Groundwork did not start within 30 seconds after requesting launch from Steam. Check Steam for a pending update or launch error")
		case <-poll.C:
		}
	}
}
