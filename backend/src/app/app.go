// Package app は、部品を作って、手で組み立てる(DI)。
package app

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/auth/turnstile"
	"github.com/launchs-org/paas-v3/src/platformbuild"
	buildcontroller "github.com/launchs-org/paas-v3/src/platformbuild/controller"
	buildmodel "github.com/launchs-org/paas-v3/src/platformbuild/model"
	buildservice "github.com/launchs-org/paas-v3/src/platformbuild/service"
	registryclient "github.com/launchs-org/paas-v3/src/registry/client"
	registrycontroller "github.com/launchs-org/paas-v3/src/registry/controller"
	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"
	registryrepository "github.com/launchs-org/paas-v3/src/registry/repository"
	registryservice "github.com/launchs-org/paas-v3/src/registry/service"

	"gorm.io/gorm"

	admincontroller "github.com/launchs-org/paas-v3/src/admin/controller"
	adminrepository "github.com/launchs-org/paas-v3/src/admin/repository"
	adminservice "github.com/launchs-org/paas-v3/src/admin/service"
	tokencontroller "github.com/launchs-org/paas-v3/src/apitoken/controller"
	tokenrepository "github.com/launchs-org/paas-v3/src/apitoken/repository"
	tokenservice "github.com/launchs-org/paas-v3/src/apitoken/service"
	authcontroller "github.com/launchs-org/paas-v3/src/auth/controller"
	authrepository "github.com/launchs-org/paas-v3/src/auth/repository"
	authservice "github.com/launchs-org/paas-v3/src/auth/service"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/config"
	draftcontroller "github.com/launchs-org/paas-v3/src/draft/controller"
	draftrepository "github.com/launchs-org/paas-v3/src/draft/repository"
	draftservice "github.com/launchs-org/paas-v3/src/draft/service"
	githubwire "github.com/launchs-org/paas-v3/src/github"
	jobcontroller "github.com/launchs-org/paas-v3/src/job/controller"
	jobrepository "github.com/launchs-org/paas-v3/src/job/repository"
	jobservice "github.com/launchs-org/paas-v3/src/job/service"
	logscontroller "github.com/launchs-org/paas-v3/src/logs/controller"
	logsservice "github.com/launchs-org/paas-v3/src/logs/service"
	pipelinecontroller "github.com/launchs-org/paas-v3/src/pipeline/controller"
	pipelinerepository "github.com/launchs-org/paas-v3/src/pipeline/repository"
	pipelineservice "github.com/launchs-org/paas-v3/src/pipeline/service"
	portcontroller "github.com/launchs-org/paas-v3/src/portsvc/controller"
	portservice "github.com/launchs-org/paas-v3/src/portsvc/service"
	projectcontroller "github.com/launchs-org/paas-v3/src/project/controller"
	projectrepository "github.com/launchs-org/paas-v3/src/project/repository"
	projectservice "github.com/launchs-org/paas-v3/src/project/service"
	quotacontroller "github.com/launchs-org/paas-v3/src/quota/controller"
	quotarepository "github.com/launchs-org/paas-v3/src/quota/repository"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	routecontroller "github.com/launchs-org/paas-v3/src/route/controller"
	routerepository "github.com/launchs-org/paas-v3/src/route/repository"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/server"
	speccontroller "github.com/launchs-org/paas-v3/src/spec/controller"
	specrepository "github.com/launchs-org/paas-v3/src/spec/repository"
	specservice "github.com/launchs-org/paas-v3/src/spec/service"
	templatecontroller "github.com/launchs-org/paas-v3/src/template/controller"
	templatemodel "github.com/launchs-org/paas-v3/src/template/model"
	templaterepository "github.com/launchs-org/paas-v3/src/template/repository"
	templateservice "github.com/launchs-org/paas-v3/src/template/service"
	"github.com/launchs-org/paas-v3/src/template/templates"
	volumecontroller "github.com/launchs-org/paas-v3/src/volume/controller"
	volumerepository "github.com/launchs-org/paas-v3/src/volume/repository"
	volumeservice "github.com/launchs-org/paas-v3/src/volume/service"
	workloadcontroller "github.com/launchs-org/paas-v3/src/workload/controller"
	workloadrepository "github.com/launchs-org/paas-v3/src/workload/repository"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// App は、組み立てた部品(HTTP の入口と、背景で動かす処理)。
type App struct {
	// Handler は、HTTP の入口。
	Handler http.Handler
	// Auth は、認証の service(コマンドも使う)。
	Auth *authservice.AuthService
	// Projects は、見回りを持つ project の service。
	Projects *projectservice.ProjectService
	// Quotas は、利用者の上限を引く repository。
	Quotas *quotarepository.LedgerRepository
	// Jobs は、予定の見回りを持つジョブの service。
	Jobs *jobservice.JobService
	// Pipelines は、実行の見回りを持つパイプラインの service。
	Pipelines *pipelineservice.PipelineService
	// Builds は、ビルドの結果を spec にする見回りを持つ。
	Builds *buildservice.BuildService
	// Images は、push したイメージの記録と掃除。レジストリの設定が無ければ nil。
	Images *registryservice.CleanupService
	// Applies は、適用の記録(起動のときに、途中のものを終わらせる)。
	Applies *templaterepository.ApplyRepository
	// Specs は、spec の版の自動の入れ替えを持つ。
	Specs *specservice.SpecService
	// GitHub は、GitHub 連携の見回りを持つ。
	GitHub *githubwire.Module
}

// Wire は、部品を作ってつなぐ(手で組み立てる DI)。background は、サーバーが止まるまで有効な context。
//
//nolint:funlen // 手で組み立てる DI は、部品の数だけ長くなる(分けると、何が何に依るかを追いにくくなる)
func Wire(background context.Context, settings config.Config, database *gorm.DB, clock func() time.Time) (*App, error) {
	box, boxError := secretbox.New(settings.SecretKey)
	if boxError != nil {
		return nil, boxError
	}
	registry, registryError := templatemodel.Load(templates.FS)
	if registryError != nil {
		return nil, registryError
	}
	client := runtime.NewClient(settings.RuntimeURL, settings.RuntimeAPIKey)
	ledger := quotarepository.NewLedgerRepository(database, clock)
	images := newRegistry(settings, clock)

	authStore := authrepository.NewAuthRepository(database)
	authService, authError := authservice.NewAuthService(authStore, settings.SignupMode, clock)
	if authError != nil {
		return nil, authError
	}
	clientIP := authcontroller.NewClientIP(settings.TrustedProxies)
	authController := authcontroller.NewAuthController(authService, settings.SecureCookie(), clientIP,
		authcontroller.PublicURL{AppDomain: settings.AppDomain, Scheme: settings.URLScheme})

	projectStore := projectrepository.NewProjectRepository(database, clock)
	// 掃除は、プロジェクトと登録を消す前の記録にも使う。レジストリが無ければ、interface を nil のままにする。
	cleanup := newCleanup(settings, images, cleanupParts{database: database, client: client, box: box, clock: clock})
	var recorder projectservice.ImageRecorder
	if cleanup != nil {
		recorder = cleanup
	}
	projects := projectservice.NewProjectService(projectStore, ledger, client, recorder)
	// 対象に選んだプロジェクトは、本人のものだけにする。
	tokens := tokenservice.NewTokenService(tokenrepository.NewTokenRepository(database), authStore, func(ctx context.Context, userID string, projectID string) error {
		_, getError := projects.Get(ctx, userID, projectID)
		return getError
	}, settings.PublicOrigin, clock)
	authController.UseTokens(tokens)
	if settings.TurnstileSecretKey != "" {
		authController.UseHumanVerifier(turnstile.NewVerifier(settings.TurnstileSecretKey, turnstile.VerifyURL), settings.TurnstileSiteKey)
	}
	workloadStore := workloadrepository.NewWorkloadRepository(database, clock)
	workloads := workloadservice.NewWorkloadService(projects, client, workloadStore, ledger, workloadservice.Settings{Box: box, URLScheme: settings.URLScheme, Templates: registry, Clock: clock, Registry: images})
	specs := specservice.NewSpecService(projects, specrepository.NewSpecRepository(database, clock), workloads, box)
	drafts := draftservice.NewDraftService(projects, draftrepository.NewDraftRepository(database, clock), box)
	volumes := volumeservice.NewVolumeService(projects, client, volumerepository.NewVolumeRepository(database), ledger, workloads)
	routes := routeservice.NewRouteService(projects, client, workloadStore, routerepository.NewHostRepository(database, clock), routeservice.Settings{AppDomain: settings.AppDomain, URLScheme: settings.URLScheme, Clock: clock})
	ports := portservice.NewPortService(projects, client, workloads, net.DefaultResolver)
	logs := logsservice.NewLogService(projects, client, workloadStore)
	applies := templaterepository.NewApplyRepository(database, clock)
	templateService := templateservice.NewTemplateService(background, registry, templateservice.Parts{Projects: projects, Store: applies, Creator: templateservice.NewCreator(workloads, volumes, routes), Limits: ledger, Box: box})

	jobs := jobservice.NewJobService(jobservice.Parts{Store: jobrepository.NewJobRepository(database, clock), Runtime: client, Specs: specs, Projects: projects, Lookup: projectStore, Gate: ledger, Registry: images}, clock)
	var capacity buildservice.Capacity
	if cleanup != nil {
		capacity = cleanup
	}
	buildStore, planner := platformbuild.Wire(database, images, settings.Registry, capacity)
	pipelines := pipelineservice.NewPipelineService(pipelineservice.Parts{Store: pipelinerepository.NewPipelineRepository(database, clock), Runtime: client, Specs: specs,
		Projects: projects, Lookup: projectStore, Gate: ledger, Box: box, Builtin: planner, Registry: images}, clock)
	buildParts := buildservice.Parts{Store: buildStore, Pipelines: pipelines, Specs: specs, Routes: routes, Projects: projects, Registry: images, Images: recorder}
	if cleanup != nil {
		buildParts.Usage = cleanup
	}
	builds := buildservice.NewBuildService(buildParts, clock)
	github := githubwire.Wire(githubwire.Parts{Database: database, Clock: clock, Box: box, Settings: settings, SessionCookie: authcontroller.CookieName,
		Projects: projects, Workloads: workloads, Specs: specs, Jobs: jobs, Volumes: volumes, Routes: routes, Limits: ledger})

	admins := adminservice.NewAdminService(adminrepository.NewAdminRepository(database, clock), authService, ledger, clock)
	admins.SetRegistryCapacity(settings.Registry.CapacityBytes)

	handler := server.New(authcontroller.OriginGuard(settings.PublicOrigin), authController.RequireUser, server.NewDependencyHealth(database, client),
		authController,
		tokencontroller.NewTokenController(tokens, clientIP.Of),
		quotacontroller.NewQuotaController(quotaservice.NewQuotaService(ledger)),
		projectcontroller.NewProjectController(projects),
		workloadcontroller.NewWorkloadController(workloads),
		speccontroller.NewSpecController(specs),
		draftcontroller.NewDraftController(drafts),
		volumecontroller.NewVolumeController(volumes),
		portcontroller.NewPortController(ports),
		routecontroller.NewRouteController(routes),
		logscontroller.NewLogController(logs),
		templatecontroller.NewTemplateController(templateService),
		github.Connection, github.Links, github.Hooks,
		jobcontroller.NewJobController(jobs),
		pipelinecontroller.NewPipelineController(pipelines),
		buildcontroller.NewBuildController(builds),
		registrycontroller.NewTokenController(images),
		admincontroller.NewAdminController(admins, clientIP),
	)
	return &App{Handler: handler, Specs: specs, Auth: authService, Projects: projects, Quotas: ledger, Jobs: jobs, Pipelines: pipelines, Builds: builds, Images: cleanup, Applies: applies, GitHub: github}, nil
}

// newRegistry は、PaaS のレジストリを作る。基盤でのビルドの設定が無ければ nil で、その機能だけが止まる。
func newRegistry(settings config.Config, clock func() time.Time) *registrymodel.Registry {
	if !settings.Registry.Enabled() {
		return nil
	}
	return registrymodel.New(settings.Registry.PushHost, settings.Registry.PullHost, settings.Registry.Service,
		registrymodel.Keys{Token: settings.Registry.TokenKey, Password: settings.SecretKey}, clock)
}

// cleanupParts は、掃除の部品を作るのに使うもの。
type cleanupParts struct {
	database *gorm.DB
	client   *runtime.Client
	box      *secretbox.Box
	clock    func() time.Time
}

// newCleanup は、イメージの記録と掃除を作る。レジストリが無ければ nil。REGISTRY_API_URL が無ければ、記録だけする。
func newCleanup(settings config.Config, images *registrymodel.Registry, parts cleanupParts) *registryservice.CleanupService {
	if images == nil {
		return nil
	}
	cleanup := registryservice.Parts{Store: registryrepository.NewImageRepository(parts.database, parts.clock), Runtime: parts.client, Box: parts.box,
		Retention: registrymodel.Retention{Keep: settings.Registry.Keep, Grace: settings.Registry.CleanupGrace},
		Interval:  settings.Registry.CleanupInterval, PushStep: buildmodel.StepPush,
		Limits: registryservice.Limits{Image: settings.Registry.MaxImageBytes, Project: settings.Registry.ProjectLimitBytes}}
	if settings.Registry.APIURL != "" {
		cleanup.Registry = registryclient.NewZot(settings.Registry.APIURL, images)
	}
	return registryservice.NewCleanupService(cleanup, parts.clock)
}
