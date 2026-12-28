// Package config は、接続先とトークンの保存を持つ。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Config は、接続の設定。
type Config struct {
	// URL は、launchs を開くときの URL(パスは持たない)。
	URL string `json:"url"`
	// Token は、API トークン。
	Token string `json:"token"`
	// Project は、--project を省いたときのプロジェクト(ID)。
	Project string `json:"project,omitempty"`
}

// Path は、設定のファイルの場所。v2 の CLI の config.json とは分ける。
func Path(getenv func(string) string) (string, error) {
	if custom := getenv("LAUNCHS_CONFIG"); custom != "" {
		return custom, nil
	}
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, homeError := os.UserHomeDir()
		if homeError != nil {
			return "", fmt.Errorf("ホームの場所が分かりません: %w", homeError)
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "launchs", "paas.json"), nil
}

// Load は、保存した設定を読む。無ければ空。
func Load(path string) (Config, error) {
	data, readError := os.ReadFile(path) //nolint:gosec // 自分の設定のファイル
	if errors.Is(readError, fs.ErrNotExist) {
		return Config{}, nil
	}
	if readError != nil {
		return Config{}, fmt.Errorf("設定を読めません: %w", readError)
	}
	var loaded Config
	if decodeError := json.Unmarshal(data, &loaded); decodeError != nil {
		return Config{}, fmt.Errorf("設定の形が正しくありません(%s)", path)
	}
	return loaded, nil
}

// Write は、本人だけが読める形で書く。
func Write(path string, value Config) error {
	if mkdirError := os.MkdirAll(filepath.Dir(path), 0o700); mkdirError != nil {
		return fmt.Errorf("設定の場所を作れません: %w", mkdirError)
	}
	encoded, encodeError := json.MarshalIndent(value, "", "  ")
	if encodeError != nil {
		return fmt.Errorf("設定を書けません: %w", encodeError)
	}
	// 途中まで書いたファイルや、前の権限が残らないように、別のファイルに書いてから置き換える。
	temporary := path + ".tmp"
	_ = os.Remove(temporary)
	if writeError := os.WriteFile(temporary, encoded, 0o600); writeError != nil {
		return fmt.Errorf("設定を書けません: %w", writeError)
	}
	if renameError := os.Rename(temporary, path); renameError != nil {
		return fmt.Errorf("設定を書けません: %w", renameError)
	}
	return nil
}

// NormalizeURL は、接続先を整える。https:// は省ける。パスは捨てる。
// 外への http は、トークンが平文で流れるので断る。
func NormalizeURL(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	parsed, parseError := url.Parse(text)
	if parseError != nil || parsed.Host == "" || parsed.User != nil {
		return "", errors.New("接続先の URL が正しくありません")
	}
	host := parsed.Hostname()
	local := host == "localhost" || strings.HasSuffix(host, ".localtest.me")
	if address := net.ParseIP(host); address != nil && address.IsLoopback() {
		local = true
	}
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !local) {
		return "", errors.New("https:// の URL にしてください(http は手元の接続だけ使えます)")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}
