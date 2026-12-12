package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// packageManager は git などを入れるのに使う道具。macOS では Homebrew
const packageManager = "brew"

// Homebrew の公式のインストール手順。sudo のパスワードを聞かれるのでターミナルで流す
const brewInstallCommand = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`

// addToolPaths は Homebrew などの置き場所を PATH に足す。
// Finder から起動した GUI アプリの PATH は /usr/bin:/bin:/usr/sbin:/sbin だけで、
// シェルの設定を読まないので、brew や brew で入れた道具が見つからない
func addToolPaths() {
	home, _ := os.UserHomeDir()
	have := map[string]bool{}
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		have[p] = true
	}
	var add []string
	for _, p := range []string{filepath.Join(home, ".local", "bin"), nodeBinDir(), "/opt/homebrew/bin", "/usr/local/bin"} {
		if !have[p] {
			add = append(add, p)
		}
	}
	if len(add) > 0 {
		// /usr/bin の git より Homebrew の git を先に使うよう、前に足す
		os.Setenv("PATH", strings.Join(append(add, os.Getenv("PATH")), string(os.PathListSeparator)))
	}
}

// installPackageManager は Homebrew を入れる
func (a *App) installPackageManager() error {
	return openTerminal(brewInstallCommand)
}

// installPackage は git・gh・claude を Homebrew で入れる
func installPackage(name string) error {
	if name == "claude" {
		return runBrew("install", "--cask", "claude-code")
	}
	return runBrew("install", name)
}

// hasGit は git が使えるか。/usr/bin/git は Xcode のコマンドラインツールがないと動かない。
// 実行して確かめるとツールのインストールを勧めるダイアログが出てしまうので、ツールの有無を見る
func hasGit() bool {
	path, err := exec.LookPath("git")
	if err != nil {
		return false
	}
	if path != "/usr/bin/git" {
		return true
	}
	return command("xcode-select", "-p").Run() == nil
}

// runBrew は brew を入力待ちなしで実行する
func runBrew(args ...string) error {
	if !hasCommand("brew") {
		return fmt.Errorf("Homebrew（brew）が見つかりません。先に Homebrew を入れてください")
	}
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()

	var output bytes.Buffer
	cmd := commandContext(ctx, "brew", args...)
	cmd.Env = append(os.Environ(), "NONINTERACTIVE=1", "HOMEBREW_NO_ENV_HINTS=1")
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("brew %s が %s 以内に終わりませんでした", strings.Join(args, " "), installTimeout)
		}
		return fmt.Errorf("brew %s: %s", strings.Join(args, " "), strings.TrimSpace(output.String()))
	}
	return nil
}

// openTerminalWith はターミナルで name を args 付きで実行する。
// 入れたばかりの道具はターミナルのシェルの PATH にまだないことがあるので、見つけた場所で呼ぶ。
// clasp は #!/usr/bin/env node で node を探すので、PATH もこのアプリのものを渡す
func openTerminalWith(name string, args ...string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s が見つかりません。先に入れてください", name)
	}
	words := []string{"PATH=" + shellQuote(os.Getenv("PATH")), shellQuote(path)}
	for _, arg := range args {
		words = append(words, shellQuote(arg))
	}
	return openTerminal(strings.Join(words, " "))
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// openTerminal はターミナルの新しいウィンドウで command を実行する
func openTerminal(command string) error {
	// AppleScript の文字列に入れるので、\ と " をエスケープする
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(command)
	out, err := exec.Command("osascript",
		"-e", `tell application "Terminal"`,
		"-e", "activate",
		"-e", `do script "`+quoted+`"`,
		"-e", "end tell").CombinedOutput()
	if err != nil {
		return fmt.Errorf("ターミナルを開けませんでした: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
