package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
)

const (
	// 親のプロセスと切り離して起動する（CREATE_NEW_PROCESS_GROUP）
	createNewProcessGroup = 0x00000200
)

// installUpdate は最新のリリースのインストーラーをダウンロードし、このアプリが終わってから
// 黙って（/S で）インストールして起動し直すよう PowerShell に頼む。
// 動いている hidume.exe は上書きできないので、終わるのを待ってから入れる
func installUpdate(ctx context.Context) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	name, url, sum, err := latestAsset(ctx, func(tag string) string {
		return fmt.Sprintf("hidume-%s-windows-amd64-installer.exe", tag)
	})
	if err != nil {
		return err
	}
	// 入れ終わるまで残しておき、PowerShell が消す
	tmp, err := os.MkdirTemp("", "hidume-update-")
	if err != nil {
		return err
	}
	installer := filepath.Join(tmp, name)
	if err := downloadFile(ctx, url, installer, sum); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if err := installAfterExit(installer, tmp, exe); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("アップデートを始められませんでした: %w", err)
	}
	return nil
}

// installAfterExit は、このプロセスが終わるのを待ってから installer を実行し、tmp を消して exe を起動する PowerShell を起動する。
// インストールに失敗しても、今の exe を起動し直す
func installAfterExit(installer, tmp, exe string) error {
	script := strings.Join([]string{
		"Wait-Process -Id " + strconv.Itoa(os.Getpid()) + " -ErrorAction SilentlyContinue",
		"try { Start-Process -FilePath " + psQuote(installer) + " -ArgumentList '/S' -Wait } catch {}",
		"Remove-Item -LiteralPath " + psQuote(tmp) + " -Recurse -Force -ErrorAction SilentlyContinue",
		"Start-Process -FilePath " + psQuote(exe),
	}, "; ")
	// コマンドラインのエスケープに悩まないよう、UTF-16LE の base64 で渡す
	encoded := utf16.Encode([]rune(script))
	buf := make([]byte, len(encoded)*2)
	for i, c := range encoded {
		buf[2*i], buf[2*i+1] = byte(c), byte(c>>8)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(buf))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | createNewProcessGroup}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// psQuote は PowerShell の ' で囲む文字列にする
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
