package main

import (
	"context"
	"os/exec"
	"syscall"
)

func railwayMapCommand(ctx context.Context, helper, maps, delta string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
	return cmd
}
