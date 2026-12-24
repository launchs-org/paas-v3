package config

import (
	"regexp"
	"strings"
)

// GitHub は、GitHub 連携の設定。ClientID と ClientSecret の両方が無いときは、連携だけを止める(backend は起動する)。
type GitHub struct {
	// ClientID は、OAuth App の ID(公開してよい値)。
	ClientID string
	// ClientSecret は、OAuth App の秘密(秘密)。
	ClientSecret string
	// RedirectURL は、GitHub の許可のあとに戻る URL(OAuth App に登録した値と同じにする)。
	RedirectURL string
	// NotifyURL は、workflow がビルドの終わりを知らせる、この backend の公開 URL(https のオリジンだけ。GitHub の OIDC の audience にもなる)。
	// https でなければ空にして、知らせの工程を workflow に入れない(見回りだけで追いつく)。
	NotifyURL string
	// InstanceID は、この PaaS の ID。workflow のファイル名(<ID>-launchs.yml)になり、同じリポジトリを複数の PaaS が別々に使える。
	InstanceID string
	// WebBaseURL、APIBaseURL、RegistryBaseURL、JWKSURL は、GitHub の接続先。空なら本物の GitHub。試験で偽の GitHub に差し替えるために持つ。
	WebBaseURL      string
	APIBaseURL      string
	RegistryBaseURL string
	JWKSURL         string
	// ImageRef は、ビルドしたイメージの参照を決める関数。nil なら「イメージ名:コミット」。試験だけが設定する(本物の runtime が取得できるイメージに差し替えるため)。
	ImageRef func(imageName string, commit string) string
}

// Enabled は、連携を使える設定がそろっているか。
func (settings GitHub) Enabled() bool {
	return settings.ClientID != "" && settings.ClientSecret != "" && settings.RedirectURL != ""
}

// instanceIDPattern は、InstanceID に使える形(ファイル名と workflow の参照に、そのまま入れられる文字だけ)。
var instanceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)

// notifyURLPattern は、workflow に埋め込んでも安全な、知らせ先の形(https のオリジンだけ)。
var notifyURLPattern = regexp.MustCompile(`^https://[A-Za-z0-9.-]+(:[0-9]+)?$`)

// loadGitHub は、GitHub 連携の設定を読む。形の誤りは problems に足す。設定が無いのは誤りではない(連携が止まるだけ)。
func loadGitHub(lookup func(string) string, appDomain string, publicOrigin string, problems *[]string) GitHub {
	trimmed := func(name string) string { return strings.TrimSpace(lookup(name)) }
	settings := GitHub{
		ClientID:        trimmed("GITHUB_CLIENT_ID"),
		ClientSecret:    trimmed("GITHUB_CLIENT_SECRET"),
		RedirectURL:     valueOr(lookup("GITHUB_REDIRECT_URL"), publicOrigin+"/api/v1/github/callback"),
		WebBaseURL:      strings.TrimRight(trimmed("GITHUB_WEB_BASE_URL"), "/"),
		APIBaseURL:      strings.TrimRight(trimmed("GITHUB_API_BASE_URL"), "/"),
		RegistryBaseURL: strings.TrimRight(trimmed("GITHUB_REGISTRY_BASE_URL"), "/"),
		JWKSURL:         trimmed("GITHUB_JWKS_URL"),
	}
	notify := strings.TrimRight(valueOr(lookup("GITHUB_NOTIFY_URL"), publicOrigin), "/")
	if notifyURLPattern.MatchString(notify) {
		settings.NotifyURL = notify
	}
	settings.InstanceID = trimmed("GITHUB_INSTANCE_ID")
	if settings.InstanceID == "" {
		settings.InstanceID = instanceIDFrom(appDomain)
	}
	if !instanceIDPattern.MatchString(settings.InstanceID) {
		*problems = append(*problems, "GITHUB_INSTANCE_ID は英小文字・数字・- だけの 31 文字以内にしてください")
	}
	return settings
}

// instanceIDFrom は、APP_DOMAIN から、InstanceID の既定を作る(英小文字・数字以外は - にして、31 文字までにする)。
func instanceIDFrom(appDomain string) string {
	var builder strings.Builder
	for _, character := range strings.ToLower(appDomain) {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') {
			builder.WriteRune(character)
		} else {
			builder.WriteRune('-')
		}
	}
	id := strings.Trim(builder.String(), "-")
	if len(id) > 31 {
		id = strings.Trim(id[:31], "-")
	}
	return id
}
