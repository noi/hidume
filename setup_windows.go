package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// packageManager は git などを入れるのに使う道具。Windows では winget（Windows に入っている「アプリ インストーラー」）
const packageManager = "winget"

// winget が入っていないときに開く、Microsoft Store の「アプリ インストーラー」のページ
const appInstallerURL = "https://apps.microsoft.com/detail/9NBLGGH4NNS1"

// winget で入れるときのパッケージの ID
var wingetPackages = map[string]string{
	"git":    "Git.Git",
	"gh":     "GitHub.cli",
	"claude": "Anthropic.ClaudeCode",
}

// 新しいコンソールのウィンドウを開いて起動する（CREATE_NEW_CONSOLE）
const createNewConsole = 0x00000010

// addToolPaths は PATH を、レジストリにある今の PATH（システムとユーザー）で取り直す。
// 起動したときの環境変数のままだと、winget などで入れたばかりの道具が見つからない。
// ~/.local/bin（Claude Code の置き場所）と、hidume が入れた Node.js の置き場所も足す
func addToolPaths() {
	home, _ := os.UserHomeDir()
	paths := []string{filepath.Join(home, ".local", "bin"), nodeBinDir()}
	paths = append(paths, registryPath(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)...)
	paths = append(paths, registryPath(registry.CURRENT_USER, `Environment`)...)
	paths = append(paths, filepath.SplitList(os.Getenv("PATH"))...)

	// 大文字と小文字を区別しないので、そろえて重なりを除く
	seen := map[string]bool{}
	var merged []string
	for _, p := range paths {
		key := strings.ToLower(filepath.Clean(p))
		if p == "" || seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, p)
	}
	os.Setenv("PATH", strings.Join(merged, string(os.PathListSeparator)))
}

// registryPath はレジストリの key にある Path を、%USERPROFILE% などを展開して分ける
func registryPath(root registry.Key, key string) []string {
	k, err := registry.OpenKey(root, key, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	value, _, err := k.GetStringValue("Path")
	if err != nil {
		return nil
	}
	if expanded, err := registry.ExpandString(value); err == nil {
		value = expanded
	}
	return filepath.SplitList(value)
}

// installPackageManager は winget を入れる。winget は Microsoft Store の「アプリ インストーラー」に入っているので、そのページを開く
func (a *App) installPackageManager() error {
	return a.OpenURL(appInstallerURL)
}

// installPackage は git・gh・claude を winget で入れる。
// git などはインストーラーが管理者の権限を求めるので、ユーザーアカウント制御の確認が出ることがある
func installPackage(name string) error {
	id := wingetPackages[name]
	if !hasCommand("winget") {
		return fmt.Errorf("winget が見つかりません。先に「アプリ インストーラー」を入れてください")
	}
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()

	args := []string{"install", "--id", id, "--exact", "--source", "winget", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}
	var output bytes.Buffer
	cmd := commandContext(ctx, "winget", args...)
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("winget install %s が %s 以内に終わりませんでした", id, installTimeout)
		}
		return fmt.Errorf("winget install %s: %s", id, strings.TrimSpace(output.String()))
	}
	// 入れた道具の置き場所は、レジストリの PATH に足されている
	addToolPaths()
	return nil
}

// hasGit は git が使えるか
func hasGit() bool {
	return hasCommand("git")
}

// openTerminalWith は新しいコンソールのウィンドウで name を args 付きで実行する。
// 終わってもウィンドウを閉じないよう cmd /k で動かす。PATH はこのアプリのものを引き継ぐ
func openTerminalWith(name string, args ...string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s が見つかりません。先に入れてください", name)
	}
	words := []string{syscall.EscapeArg(path)}
	for _, arg := range args {
		words = append(words, syscall.EscapeArg(arg))
	}
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		comspec = "cmd.exe"
	}
	cmd := exec.Command(comspec)
	// cmd /k は、先頭と末尾の " を 1 組だけ外して残りをそのまま実行する。
	// Go の引数のエスケープとは合わないので、コマンドラインをそのまま渡す
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `cmd.exe /k "` + strings.Join(words, " ") + `"`,
		CreationFlags: createNewConsole,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ターミナルを開けませんでした: %w", err)
	}
	return cmd.Process.Release()
}
