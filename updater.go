package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// version はこのアプリのバージョン（v を付けない 1.2.3）。
// リリースのビルドで -ldflags "-X main.version=1.2.3" で埋め込む。手元のビルドでは空で、アップデートを確かめない
var version = ""

const (
	// 最新のリリース。プレリリースとドラフトは含まない
	latestReleaseURL = "https://api.github.com/repos/" + releaseRepo + "/releases/latest"
	releaseRepo      = "noi/hidume"
	// 最新のリリースを調べる時間の上限
	updateCheckTimeout = 15 * time.Second
	// dmg やインストーラーのダウンロードと差し替えにかかる時間の上限
	updateInstallTimeout = 10 * time.Minute
	// メニューの「アップデートを確認」を押したことをフロントに知らせるイベント
	updateCheckEvent = "update-check"
)

// UpdateInfo はアップデートがあるかの結果
type UpdateInfo struct {
	// 今のバージョン（v1.2.3）。手元のビルドなら空
	Current string `json:"current"`
	// 最新のリリースのバージョン（v1.2.3）。手元のビルドなら空
	Latest string `json:"latest"`
	// 最新のリリースが今より新しいか
	Available bool `json:"available"`
	// 最新のリリースのページ。変更点を見るのに開く
	URL string `json:"url"`
}

// githubRelease は GitHub の API が返すリリースのうち、使うところ
type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		// sha256:<16 進>
		Digest string `json:"digest"`
	} `json:"assets"`
}

// CheckUpdate は GitHub の最新のリリースが今のバージョンより新しいかを調べる
func (a *App) CheckUpdate() (UpdateInfo, error) {
	if version == "" {
		return UpdateInfo{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
	defer cancel()
	var r githubRelease
	if err := fetchJSON(ctx, latestReleaseURL, &r); err != nil {
		return UpdateInfo{}, err
	}
	current := "v" + version
	return UpdateInfo{
		Current:   current,
		Latest:    r.TagName,
		Available: newerVersion(r.TagName, current),
		URL:       r.HTMLURL,
	}, nil
}

// InstallUpdate は最新のリリースを入れて、起動し直す
func (a *App) InstallUpdate() error {
	ctx, cancel := context.WithTimeout(context.Background(), updateInstallTimeout)
	defer cancel()
	if err := installUpdate(ctx); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("アップデートが %s 以内に終わりませんでした", updateInstallTimeout)
		}
		return err
	}
	runtime.Quit(a.ctx)
	return nil
}

// latestAsset は最新のリリースから、タグに合わせて name が返す名前のファイルを探し、
// ダウンロードする URL と SHA-256 を返す
func latestAsset(ctx context.Context, name func(tag string) string) (file, url, sum string, err error) {
	var r githubRelease
	if err := fetchJSON(ctx, latestReleaseURL, &r); err != nil {
		return "", "", "", err
	}
	// リリースのワークフローが付ける名前
	file = name(r.TagName)
	for _, asset := range r.Assets {
		if asset.Name != file {
			continue
		}
		sum, ok := strings.CutPrefix(asset.Digest, "sha256:")
		if !ok {
			return "", "", "", fmt.Errorf("%s のチェックサムがわかりません", file)
		}
		return file, asset.URL, sum, nil
	}
	return "", "", "", fmt.Errorf("%s のリリースに %s がありません", r.TagName, file)
}

// swapBundle は bundle を staged と入れ替える。入れ替えに失敗したら元に戻す
func swapBundle(bundle, staged string) error {
	old := filepath.Join(filepath.Dir(bundle), ".hidume-old.app")
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.Rename(bundle, old); err != nil {
		return fmt.Errorf("今の %s を入れ替えられませんでした: %w", filepath.Base(bundle), err)
	}
	if err := os.Rename(staged, bundle); err != nil {
		_ = os.Rename(old, bundle)
		return fmt.Errorf("新しい %s を置けませんでした: %w", filepath.Base(bundle), err)
	}
	_ = os.RemoveAll(old)
	return nil
}

// newerVersion は latest が current より新しいか（どちらも v1.2.3 か v1.2.3-rc.1 の形）。
// 読めない形のときは新しくないことにする
func newerVersion(latest, current string) bool {
	l, lpre, ok := parseVersion(latest)
	if !ok {
		return false
	}
	c, cpre, ok := parseVersion(current)
	if !ok {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	// 同じ番号なら、プレリリースより正式なリリースが新しい。プレリリースどうしは比べない
	return lpre == "" && cpre != ""
}

// parseVersion は v1.2.3-rc.1 を [1 2 3] と rc.1 に分ける
func parseVersion(v string) ([3]int, string, bool) {
	var n [3]int
	v, ok := strings.CutPrefix(v, "v")
	if !ok {
		return n, "", false
	}
	v, pre, _ := strings.Cut(v, "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, "", false
	}
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 {
			return n, "", false
		}
		n[i] = x
	}
	return n, pre, true
}
