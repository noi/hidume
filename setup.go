package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const (
	// brew install や winget install にかかる時間の上限。ダウンロードとビルドで数分かかることがある
	installTimeout = 20 * time.Minute
	// ログインしているかを確かめる時間の上限。gh はネットワーク越しにトークンを確かめる
	authCheckTimeout = 15 * time.Second
)

// SetupTool は初回のセットアップでやること 1 つ分（道具を入れる、またはログインする）
type SetupTool struct {
	// brew か winget（道具を入れるための道具）/ git / gh / gh-auth（GitHub へのログイン）/ claude / claude-auth（Claude へのログイン）
	Name string `json:"name"`
	// 入っている、またはログイン済みか
	Installed bool `json:"installed"`
}

// SetupStatus は初回のセットアップの状況
type SetupStatus struct {
	// セットアップを終えたか。終えていれば起動時にヒヅメくんの自己紹介から始めない
	Done bool `json:"done"`
	// やる順に並べる。git・gh・claude は packageManager で入れ、ログインはその道具を入れてからする
	Tools []SetupTool `json:"tools"`
}

// GetSetup は初回のセットアップの状況を返す。道具を入れる手段がない OS（packageManager が空）ではセットアップしない
func (a *App) GetSetup() SetupStatus {
	// 終えていれば、ログインの確認でネットワークを待たないよう何も調べない
	if packageManager == "" || loadConfig().SetupDone {
		return SetupStatus{Done: true, Tools: []SetupTool{}}
	}
	gh, claude := hasCommand("gh"), hasCommand("claude")
	return SetupStatus{
		Tools: []SetupTool{
			{Name: packageManager, Installed: hasCommand(packageManager)},
			{Name: "git", Installed: hasGit()},
			{Name: "gh", Installed: gh},
			{Name: "gh-auth", Installed: gh && ghLoggedIn()},
			{Name: "claude", Installed: claude},
			{Name: "claude-auth", Installed: claude && claudeLoggedIn()},
		},
	}
}

// CompleteSetup はセットアップを終えたことを覚えておく
func (a *App) CompleteSetup() error {
	return updateConfig(func(c *config) { c.SetupDone = true })
}

// InstallTool は道具を入れる、またはログインする。
// パスワードの入力やブラウザでの操作が要るもの（brew・winget とログイン）はターミナルやブラウザを開いて始めるだけで、終わるのを待たない
func (a *App) InstallTool(name string) error {
	switch name {
	case packageManager:
		return a.installPackageManager()
	case "git", "gh", "claude":
		return installPackage(name)
	case "gh-auth":
		return openTerminalWith("gh", "auth", "login", "--hostname", "github.com", "--git-protocol", "https", "--web")
	case "gh-workflow":
		// CI や CD のファイル（.github/workflows）をプッシュするには、gh のログインに workflow の権限が要る
		return openTerminalWith("gh", "auth", "refresh", "--hostname", "github.com", "--scopes", "workflow")
	case "claude-auth":
		return openTerminalWith("claude", "auth", "login")
	// ここからは GAS を始めるときの準備
	case "node":
		return installNode()
	case "clasp":
		return installClasp()
	case "clasp-auth":
		return openTerminalWith("clasp", "login")
	case "gas-api":
		// 有効にしたかは確かめられないので、設定ページを開くだけ。済んだら ConfirmGasAPI で覚える
		return a.OpenURL(gasSettingsURL)
	}
	return fmt.Errorf("知らない道具です: %q", name)
}

func hasCommand(name string) bool {
	// ターミナルやほかのアプリで入れたばかりのものも見つかるよう、探す前に PATH を取り直す
	addToolPaths()
	_, err := exec.LookPath(name)
	return err == nil
}

// ghLoggedIn は gh で github.com にログインしているか
func ghLoggedIn() bool {
	ctx, cancel := context.WithTimeout(context.Background(), authCheckTimeout)
	defer cancel()
	cmd := commandContext(ctx, "gh", "auth", "status", "--hostname", "github.com")
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	return cmd.Run() == nil
}

// claudeLoggedIn は Claude Code でログインしているか
func claudeLoggedIn() bool {
	ctx, cancel := context.WithTimeout(context.Background(), authCheckTimeout)
	defer cancel()
	out, err := commandContext(ctx, "claude", "auth", "status").Output()
	if err != nil {
		return false
	}
	var status struct {
		LoggedIn bool `json:"loggedIn"`
	}
	return json.Unmarshal(out, &status) == nil && status.LoggedIn
}
