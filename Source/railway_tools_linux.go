package main

import (
	"context"
	"errors"
	"os/exec"
)

func railwayMapCommand(ctx context.Context, helper, maps, delta string) *exec.Cmd {
	return exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
}

func (launcher *Launcher) OpenRailwaySound() error {
	return errors.New("Railway Sound requires Windows")
}
