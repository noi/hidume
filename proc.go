package main

import (
	"context"
	"os/exec"
)

// command は exec.Command と同じ。Windows ではコマンドごとにコンソールのウィンドウが開かないようにする
func command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	hideWindow(cmd)
	return cmd
}

// commandContext は exec.CommandContext と同じ。Windows ではコンソールのウィンドウが開かないようにする
func commandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	return cmd
}
