//go:build !windows

package main

import "os/exec"

// hideWindow は Windows 以外では何もしない
func hideWindow(*exec.Cmd) {}
