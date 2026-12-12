package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// installUpdate は最新のリリースの dmg をダウンロードして今の hidume.app と差し替え、起動し直す。
// 動いているアプリのファイルを差し替えても、終了するまでは前の中身のまま動き続ける
func installUpdate(ctx context.Context) error {
	bundle, err := appBundle()
	if err != nil {
		return err
	}
	if err := replaceBundle(ctx, bundle); err != nil {
		return err
	}
	if err := relaunch(bundle); err != nil {
		return fmt.Errorf("アップデートしましたが、起動し直せませんでした。hidume を開き直してください: %w", err)
	}
	return nil
}

func replaceBundle(ctx context.Context, bundle string) error {
	name, url, sum, err := latestAsset(ctx, func(tag string) string {
		return fmt.Sprintf("hidume-%s-macos-universal.dmg", tag)
	})
	if err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "hidume-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	dmg := filepath.Join(tmp, name)
	if err := downloadFile(ctx, url, dmg, sum); err != nil {
		return err
	}
	mnt := filepath.Join(tmp, "mnt")
	if err := os.Mkdir(mnt, 0o700); err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, "hdiutil", "attach", "-quiet", "-nobrowse", "-readonly", "-mountpoint", mnt, dmg).CombinedOutput(); err != nil {
		return fmt.Errorf("%s を開けませんでした: %s", name, strings.TrimSpace(string(out)))
	}
	// ctx が切れていても外せるよう、ctx は渡さない
	defer exec.Command("hdiutil", "detach", "-quiet", "-force", mnt).Run()

	// 名前を変えるだけで入れ替えられるよう、今のアプリと同じフォルダーに一度コピーする
	parent := filepath.Dir(bundle)
	staged := filepath.Join(parent, ".hidume-update.app")
	if err := os.RemoveAll(staged); err != nil {
		return fmt.Errorf("%s に書き込めません。アプリを書き込めるフォルダーに置いてください: %w", parent, err)
	}
	defer os.RemoveAll(staged)
	// ditto はシンボリックリンクや拡張属性を保ったままコピーする
	if out, err := exec.CommandContext(ctx, "ditto", filepath.Join(mnt, "hidume.app"), staged).CombinedOutput(); err != nil {
		return fmt.Errorf("%s にコピーできませんでした: %s", parent, strings.TrimSpace(string(out)))
	}
	// 署名・公証していないので、念のため隔離属性を外して Gatekeeper に止められないようにする（install.sh と同じ）
	_ = exec.CommandContext(ctx, "xattr", "-dr", "com.apple.quarantine", staged).Run()
	return swapBundle(bundle, staged)
}

// appBundle は動いている hidume の .app の場所
func appBundle() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	// <bundle>.app/Contents/MacOS/hidume
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Ext(bundle) != ".app" {
		return "", fmt.Errorf("hidume が .app の中から起動されていないので、アップデートできません")
	}
	return bundle, nil
}

// relaunch は、このプロセスが終わるのを待ってから bundle を開くシェルを起動する。
// Finder などから開いたアプリは launchd のジョブで、終わると同じプロセスグループに残ったプロセスを launchd が止める。
// シェルが巻き添えにならないよう、新しいセッション（別のプロセスグループ）で起動する
func relaunch(bundle string) error {
	script := `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done; open "$2"`
	cmd := exec.Command("/bin/sh", "-c", script, "sh", strconv.Itoa(os.Getpid()), bundle)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
