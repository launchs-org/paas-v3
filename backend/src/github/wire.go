// Package github は、GitHub 連携(利用者のリポジトリの GitHub Actions でビルドし、push で入れ替える)の部品を、手で組み立てる(DI)。
package github

import (
	"log/slog"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/config"
	"github.com/launchs-org/paas-v3/src/github/client"
	"github.com/launchs-org/paas-v3/src/github/controller"
	"github.com/launchs-org/paas-v3/src/github/repository"
	"github.com/launchs-org/paas-v3/src/github/service"
)

// Parts は、GitHub 連携が、ほかの機能から借りる部品。
type Parts struct {
	// Database は、DB の接続。Clock は、今の時刻。Box は、秘密の値の暗号化。
	Database *gorm.DB
	Clock    func() time.Time
	Box      *secretbox.Box
	// Settings は、backend の設定(GitHub の設定を含む)。
	Settings config.Config
	// SessionCookie は、セッションの Cookie の名前(OAuth の state を、始めたセッションに結び付けるため)。
	SessionCookie string
	// Projects 以下は、既にある機能の service(最初のビルドの後に、これらを通してワークロードなどを作る)。
	Projects  service.ProjectGuard
	Workloads service.Workloads
	// Jobs は、ジョブの作成先。
	Jobs service.Jobs
	// Specs は、push されたイメージの反映先。
	Specs   service.Specs
	Volumes service.Volumes
	Routes  service.Routes
	Limits  service.LimitReader
}

// Module は、組み立てた部品。
type Module struct {
	// Connection と Links と Hooks は、API の入口。
	Connection *controller.ConnectionController
	Links      *controller.LinkController
	Hooks      *controller.HookController
	// Patrol は、結び付けの見回り(最初のビルドを待ってワークロードを作り、push のたびに入れ替える)。
	Patrol *service.Patrol
}

// Wire は、GitHub 連携の部品を作ってつなぐ。設定が無いときは、連携の API だけが「使えません」と答え、見回りは何もしない。
func Wire(parts Parts) *Module {
	settings := parts.Settings.GitHub
	if !settings.Enabled() && (settings.ClientID != "" || settings.ClientSecret != "") {
		slog.Warn("GitHub 連携の設定が足りないので、連携を止めます(GITHUB_CLIENT_ID と GITHUB_CLIENT_SECRET の両方が要ります)")
	}
	api := client.New(client.Config{ClientID: settings.ClientID, ClientSecret: settings.ClientSecret, RedirectURL: settings.RedirectURL, WebBaseURL: settings.WebBaseURL,
		APIBaseURL: settings.APIBaseURL, RegistryBaseURL: settings.RegistryBaseURL, InstanceID: settings.InstanceID})
	connections := service.NewConnectionService(repository.NewConnectionRepository(parts.Database, parts.Clock), api, parts.Box, settings.Enabled(), parts.Clock)
	links := repository.NewLinkRepository(parts.Database, parts.Clock)
	linkParts := service.Parts{Projects: parts.Projects, Connections: connections, Links: links, Workloads: parts.Workloads, Specs: parts.Specs, Jobs: parts.Jobs, Volumes: parts.Volumes, Routes: parts.Routes,
		Limits: parts.Limits, Box: parts.Box}
	linkSettings := service.Settings{InstanceID: settings.InstanceID, NotifyURL: settings.NotifyURL, ImageRef: settings.ImageRef}
	verifier := client.NewActionsVerifier(settings.NotifyURL, settings.JWKSURL, parts.Clock)
	return &Module{
		Connection: controller.NewConnectionController(connections, parts.SessionCookie, parts.Settings.PublicOrigin),
		Links:      controller.NewLinkController(service.NewLinkService(linkParts, linkSettings, parts.Clock)),
		Hooks:      controller.NewHookController(service.NewHookService(verifier, links, settings.InstanceID, parts.Clock)),
		Patrol:     service.NewPatrol(linkParts, linkSettings, parts.Clock),
	}
}
