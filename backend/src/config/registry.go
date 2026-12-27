package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Registry は、基盤でのビルドと、そのイメージを置くレジストリ(zot)の設定。3 つの必須の値がすべて無ければ、この機能だけを止める。
type Registry struct {
	// PushHost は、ビルドの job から見たレジストリの名前。PullHost は、ノードから見た名前。
	PushHost string
	PullHost string
	// Insecure は、push を HTTP で行うか。
	Insecure bool
	// Service は、レジストリが token に求める宛先(zot の bearer の service)。
	Service string
	// TokenKey は、token に署名する鍵(秘密)。
	TokenKey *ecdsa.PrivateKey
	// FetchImage、BuildImage、PushImage は、ビルドの step のイメージ。
	FetchImage string
	BuildImage string
	PushImage  string
	// RailpackFrontend は、Railpack でのビルドに使う frontend のイメージ。
	RailpackFrontend string
	// APIURL は、掃除で backend から呼ぶ URL(空なら掃除しない)。Keep、CleanupGrace、CleanupInterval は、掃除の設定。
	APIURL          string
	Keep            int
	CleanupGrace    time.Duration
	CleanupInterval time.Duration
	// MaxImageBytes は 1 つのイメージ(圧縮後)、ProjectLimitBytes はプロジェクトの合計の上限。CapacityBytes は、レジストリのディスクの大きさ。
	MaxImageBytes     int64
	ProjectLimitBytes int64
	CapacityBytes     int64
	// CPUMillis と MemoryMB は、build の step の大きさ。TimeoutSeconds は、ビルド全体の制限時間。
	CPUMillis      int
	MemoryMB       int
	TimeoutSeconds int
}

// Enabled は、基盤でのビルドを使える設定がそろっているか。
func (settings Registry) Enabled() bool { return settings.TokenKey != nil }

// hostPattern は、レジストリの「ホスト名[:ポート]」の形。
var hostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?$`)

// ビルドの step の既定のイメージ(動かして確かめた版に固定する)。
const (
	defaultFetchImage = "docker.io/alpine/git@sha256:9715cfe170c5ace9f686bf65e325bca30296b8ad7ba20a910e4db2df17a224d5"
	defaultBuildImage = "docker.io/moby/buildkit@sha256:0d706fe3ed5604c894881c3c2b15a15f786f90520c3e40d3954b93c03db52585"
	defaultPushImage  = "gcr.io/go-containerregistry/crane@sha256:e78770b31258a3846f878036d9c1f63fbe4c871f9f56990bf77fd95c013e3c1b"
	// 版は、builder/plan.sh が取る CLI と同じにする(計画の形が版で変わるため)。
	defaultRailpackFrontend = "ghcr.io/railwayapp/railpack-frontend:v0.46.2@sha256:89ecf01c32063c9b554e775e6dd47e35bc27f8645edb00350d6ed1caf0585a0a"
)

// loadRegistry は、レジストリの設定を読む。一部だけがある、形が違う、は problems に足す。
func loadRegistry(lookup func(string) string, problems *[]string) Registry {
	trimmed := func(name string) string { return strings.TrimSpace(lookup(name)) }
	push, pull, rawKey := trimmed("REGISTRY_PUSH_HOST"), trimmed("REGISTRY_PULL_HOST"), trimmed("REGISTRY_TOKEN_KEY")
	if push == "" && pull == "" && rawKey == "" {
		return Registry{}
	}
	if !hostPattern.MatchString(push) || !hostPattern.MatchString(pull) || rawKey == "" {
		*problems = append(*problems, "基盤でのビルドには REGISTRY_PUSH_HOST、REGISTRY_PULL_HOST(ホスト名[:ポート])、REGISTRY_TOKEN_KEY がすべて要ります")
		return Registry{}
	}
	key := parseTokenKey(rawKey)
	if key == nil {
		*problems = append(*problems, "REGISTRY_TOKEN_KEY は、EC P-256 の秘密鍵の PEM を base64 にした値にしてください")
		return Registry{}
	}
	number := func(name string, fallback int) int {
		value, parseError := strconv.Atoi(valueOr(lookup(name), strconv.Itoa(fallback)))
		if parseError != nil || value < 1 {
			*problems = append(*problems, name+" は正の整数にしてください")
		}
		return value
	}
	settings := Registry{PushHost: push, PullHost: pull, Insecure: trimmed("REGISTRY_INSECURE") == "true", Service: valueOr(lookup("REGISTRY_SERVICE"), "paas-registry"), TokenKey: key,
		FetchImage: valueOr(lookup("BUILDER_FETCH_IMAGE"), defaultFetchImage), BuildImage: valueOr(lookup("BUILDER_BUILD_IMAGE"), defaultBuildImage),
		PushImage:        valueOr(lookup("BUILDER_PUSH_IMAGE"), defaultPushImage),
		RailpackFrontend: valueOr(lookup("BUILDER_RAILPACK_FRONTEND"), defaultRailpackFrontend), CPUMillis: number("BUILD_CPU_MILLIS", 1000), MemoryMB: number("BUILD_MEMORY_MB", 2048),
		TimeoutSeconds: number("BUILD_TIMEOUT_SECONDS", 1800)}
	loadCleanup(&settings, trimmed("REGISTRY_API_URL"), number, problems)
	return settings
}

// loadCleanup は、古いイメージの掃除の設定を読む。number は、正の整数を読む。
func loadCleanup(settings *Registry, apiURL string, number func(string, int) int, problems *[]string) {
	if parsed, parseError := url.Parse(apiURL); apiURL != "" && (parseError != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil ||
		strings.Trim(parsed.Path, "/") != "" || parsed.RawQuery != "" || parsed.Fragment != "") {
		*problems = append(*problems, "REGISTRY_API_URL は http か https の「ホスト名[:ポート]」までの URL にしてください(パス、クエリ、認証の情報は入れない)")
	}
	settings.APIURL = apiURL
	settings.Keep = number("REGISTRY_KEEP", 5)
	const mebibyte = 1 << 20
	settings.MaxImageBytes = int64(number("REGISTRY_IMAGE_LIMIT_MB", 500)) * mebibyte
	settings.ProjectLimitBytes = int64(number("REGISTRY_PROJECT_LIMIT_MB", 5120)) * mebibyte
	settings.CapacityBytes = int64(number("REGISTRY_CAPACITY_MB", 30720)) * mebibyte
	settings.CleanupGrace = time.Duration(number("REGISTRY_CLEANUP_GRACE_SECONDS", 86400)) * time.Second
	settings.CleanupInterval = time.Duration(number("REGISTRY_CLEANUP_INTERVAL_SECONDS", 3600)) * time.Second
}

// parseTokenKey は、base64 にした PEM の EC P-256 の秘密鍵を読む(読めなければ nil)。
func parseTokenKey(encoded string) *ecdsa.PrivateKey {
	decoded, decodeError := base64.StdEncoding.DecodeString(encoded)
	if decodeError != nil {
		return nil
	}
	block, _ := pem.Decode(decoded)
	if block == nil {
		return nil
	}
	parsed, parseError := x509.ParsePKCS8PrivateKey(block.Bytes)
	if parseError != nil {
		return nil
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil
	}
	return key
}
