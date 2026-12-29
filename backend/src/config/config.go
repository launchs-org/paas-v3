// Package config は、環境変数から設定を読む。環境変数を読むのはここだけにする。
// 秘密の値と必須の値には既定値を持たせず、無ければ起動しない。
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// SignupOpen と SignupInvite は、登録の受け付け方。
const (
	SignupOpen   = "open"
	SignupInvite = "invite"
)

// Config は、backend の設定。
type Config struct {
	// DatabaseURL は、PostgreSQL の接続先(秘密)。
	DatabaseURL string
	// RuntimeURL は、runtime の API の URL。
	RuntimeURL string
	// RuntimeAPIKey は、runtime の鍵(秘密)。backend だけが持つ。
	RuntimeAPIKey string
	// SecretKey は、DB に入れる秘密の値を暗号化する鍵(32 バイト。秘密)。
	SecretKey []byte
	// AppDomain は、公開 URL の後ろの部分。公開 URL は <名前>-run.<AppDomain>。
	AppDomain string
	// PublicOrigin は、画面の origin(CSRF の確認と Secure の判断に使う)。
	PublicOrigin string
	// URLScheme は、公開 URL の http か https。
	URLScheme string
	// SignupMode は、open か invite。
	SignupMode string
	// ListenAddress は、待ち受けるアドレス。
	ListenAddress string
	// TrustedProxies は、X-Forwarded-For を信じる接続元。
	TrustedProxies []netip.Prefix
	// GitHub は、GitHub 連携の設定(無ければ、連携だけが止まる)。
	GitHub GitHub
	// Registry は、基盤でのビルドの設定(無ければ、この機能だけが止まる)。
	Registry Registry
	// TurnstileSiteKey と TurnstileSecretKey は、ログインと登録の確認(Cloudflare Turnstile)。両方空なら確認しない。
	TurnstileSiteKey string
	// TurnstileSecretKey は秘密。
	TurnstileSecretKey string
}

// Load は、環境変数(lookup で引く)から設定を作る。足りない必須の値と形の誤りは、まとめてエラーにする。
func Load(lookup func(string) string) (Config, error) {
	var problems []string
	need := func(name string) string {
		value := strings.TrimSpace(lookup(name))
		if value == "" {
			problems = append(problems, name+" が必要です")
		}
		return value
	}
	settings := Config{
		DatabaseURL:   need("DATABASE_URL"),
		RuntimeURL:    strings.TrimRight(need("RUNTIME_URL"), "/"),
		RuntimeAPIKey: need("RUNTIME_API_KEY"),
		AppDomain:     strings.ToLower(need("APP_DOMAIN")),
		PublicOrigin:  strings.TrimRight(need("PUBLIC_ORIGIN"), "/"),
		SignupMode:    valueOr(lookup("SIGNUP_MODE"), SignupInvite),
		ListenAddress: valueOr(lookup("LISTEN_ADDRESS"), ":8080"),
	}
	rawKey := need("SECRET_ENCRYPTION_KEY")
	if rawKey != "" {
		key, decodeError := base64.StdEncoding.DecodeString(rawKey)
		if decodeError != nil || len(key) != 32 {
			problems = append(problems, "SECRET_ENCRYPTION_KEY は base64 で 32 バイトの値にしてください")
		}
		settings.SecretKey = key
	}
	if settings.SignupMode != SignupOpen && settings.SignupMode != SignupInvite {
		problems = append(problems, "SIGNUP_MODE は open か invite にしてください")
	}
	if origin, parseError := url.Parse(settings.PublicOrigin); settings.PublicOrigin != "" && (parseError != nil || origin.Host == "") {
		problems = append(problems, "PUBLIC_ORIGIN は URL にしてください")
	}
	settings.URLScheme = valueOr(lookup("APP_URL_SCHEME"), "https")
	proxies, proxyProblem := parseProxies(lookup("TRUSTED_PROXY_CIDRS"))
	if proxyProblem != "" {
		problems = append(problems, proxyProblem)
	}
	settings.TrustedProxies = proxies
	settings.GitHub = loadGitHub(lookup, settings.AppDomain, settings.PublicOrigin, &problems)
	settings.Registry = loadRegistry(lookup, &problems)
	settings.TurnstileSiteKey = strings.TrimSpace(lookup("TURNSTILE_SITE_KEY"))
	settings.TurnstileSecretKey = strings.TrimSpace(lookup("TURNSTILE_SECRET_KEY"))
	// 片方だけだと、確認のつもりで何も確認しない状態になりうるので、起動を止める。
	if (settings.TurnstileSiteKey == "") != (settings.TurnstileSecretKey == "") {
		problems = append(problems, "TURNSTILE_SITE_KEY と TURNSTILE_SECRET_KEY は両方入れるか、両方空にしてください")
	}
	if len(problems) > 0 {
		return Config{}, errors.New("設定が正しくありません: " + strings.Join(problems, "、"))
	}
	return settings, nil
}

// SecureCookie は、Cookie に Secure を付けるか(画面が https のとき)。
func (settings Config) SecureCookie() bool {
	return strings.HasPrefix(settings.PublicOrigin, "https://")
}

// valueOr は、空なら既定値を返す。
func valueOr(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

// parseProxies は、カンマ区切りの CIDR を読む。
func parseProxies(text string) ([]netip.Prefix, string) {
	var prefixes []netip.Prefix
	for _, part := range strings.Split(text, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		prefix, parseError := netip.ParsePrefix(trimmed)
		if parseError != nil {
			return nil, fmt.Sprintf("TRUSTED_PROXY_CIDRS の %q は CIDR ではありません", trimmed)
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, ""
}

// IntOr は、整数の環境変数を読む(使われていなければ既定値)。
func IntOr(text string, fallback int) int {
	value, parseError := strconv.Atoi(strings.TrimSpace(text))
	if parseError != nil {
		return fallback
	}
	return value
}
