package main

import (
	"context"
	"os/exec"
)

func railwayMapCommand(ctx context.Context, helper, maps, delta string) *exec.Cmd {
	return exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
}
