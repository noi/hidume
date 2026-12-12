//go:build !darwin && !windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// packageManager は空にして、初回のセットアップをしない
const packageManager = ""

// addToolPaths は ~/.local/bin と、hidume が入れた Node.js の置き場所を PATH に足す
func addToolPaths() {
	home, _ := os.UserHomeDir()
	have := map[string]bool{}
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		have[p] = true
	}
	var add []string
	for _, p := range []string{filepath.Join(home, ".local", "bin"), nodeBinDir()} {
		if !have[p] {
			add = append(add, p)
		}
	}
	if len(add) > 0 {
		os.Setenv("PATH", strings.Join(append(add, os.Getenv("PATH")), string(os.PathListSeparator)))
	}
}

func (a *App) installPackageManager() error {
	return fmt.Errorf("この OS では道具を入れられません")
}

func installPackage(name string) error {
	return fmt.Errorf("この OS では %s を入れられません。手で入れてください", name)
}

func hasGit() bool {
	return hasCommand("git")
}

func openTerminalWith(name string, args ...string) error {
	return fmt.Errorf("この OS ではターミナルを開けません。ターミナルで %s を実行してください", strings.Join(append([]string{name}, args...), " "))
}
