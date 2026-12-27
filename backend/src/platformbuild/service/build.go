package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	specmodel "github.com/launchs-org/paas-v3/src/spec/model"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	pipelinemodel "github.com/launchs-org/paas-v3/src/pipeline/model"
	pipelineservice "github.com/launchs-org/paas-v3/src/pipeline/service"
	"github.com/launchs-org/paas-v3/src/platformbuild/model"
	"github.com/launchs-org/paas-v3/src/platformbuild/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	specservice "github.com/launchs-org/paas-v3/src/spec/service"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// BuildStore は、登録の保存先(repository が満たす)。
type BuildStore interface {
	SetRebuild(ctx context.Context, build model.Build) error
	Create(ctx context.Context, build model.Build) error
	Find(ctx context.Context, pipelineID string) (model.Build, error)
	List(ctx context.Context, projectID string) ([]model.Build, error)
	Unpublished(ctx context.Context, now time.Time) ([]model.Build, error)
	SucceededRun(ctx context.Context, pipelineID string) (string, string, error)
	Published(ctx context.Context, build model.Build) error
}

// Pipelines は、組み込みのパイプラインの手順(pipeline の service が満たす)。
type Pipelines interface {
	CreateBuiltin(ctx context.Context, pipeline pipelinemodel.Pipeline) error
	RemoveBuiltin(ctx context.Context, userID string, projectID string, pipelineID string) error
	Start(ctx context.Context, userID string, projectID string, pipelineID string) (pipelineservice.RunView, error)
}

// Specs は、結果を反映する spec の手順(spec の service が満たす)。
type Specs interface {
	Versions(ctx context.Context, userID string, projectID string, specID string) ([]specservice.VersionView, error)
	ReplaceImage(ctx context.Context, target specservice.Replacement) error
	MarkBuilt(ctx context.Context, specID string, commit string) error
	Create(ctx context.Context, userID string, projectID string, name string, content runtime.SpecInput) (specservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]specservice.View, error)
	PushImage(ctx context.Context, userID string, projectID string, specID string, pushed specmodel.Pushed) error
	Launch(ctx context.Context, userID string, projectID string, specID string, input specservice.LaunchInput) (workloadservice.View, error)
}

// Routes は、公開 URL を作る手順(route の service が満たす)。
type Routes interface {
	Create(ctx context.Context, userID string, projectID string, target routeservice.Target) (routeservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]routeservice.View, error)
	SetAlias(ctx context.Context, userID string, projectID string, name string, alias string) (routeservice.View, error)
}

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// ImageRecorder は、push したイメージの記録(registry の service が満たす)。
type ImageRecorder interface {
	Record(ctx context.Context) error
}

// Parts は、使う部品。
type Parts struct {
	Store     BuildStore
	Pipelines Pipelines
	Specs     Specs
	Routes    Routes
	Projects  ProjectGuard
	// Images は、登録を消す前に、push したイメージを記録する(レジストリが無ければ nil)。
	Images ImageRecorder
	// Usage は、イメージの使用量(レジストリが無ければ nil)。
	Usage UsageReader
	// Registry は、レジストリ。nil なら、この機能は使えない。
	Registry *registrymodel.Registry
}

// BuildService は、ビルドの登録の手順を持つ。
type BuildService struct {
	parts Parts
	clock func() time.Time
}

// NewBuildService は、サービスを作る。
func NewBuildService(parts Parts, clock func() time.Time) *BuildService {
	return &BuildService{parts: parts, clock: clock}
}

// View は、登録の応答の形。ID は、組み込みのパイプラインの ID と同じ。
type View struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Repository string       `json:"repository"`
	Branch     string       `json:"branch"`
	Context    string       `json:"context"`
	Method     string       `json:"method"`
	Dockerfile string       `json:"dockerfile"`
	Ports      []model.Port `json:"ports"`
	Publish    bool         `json:"publish"`
	Alias      string       `json:"alias"`
	// SpecID は、ビルドで作った spec(まだ無ければ空)。PublishError は、spec にできなかった理由。
	SpecID       string `json:"spec_id"`
	PublishError string `json:"publish_error"`
}

// viewOf は、登録を応答の形にする。
func viewOf(build model.Build) View {
	return View{ID: build.ID, Name: build.Name, Repository: build.Repository, Branch: build.Branch, Context: build.Context, Method: build.Method, Dockerfile: build.Dockerfile,
		Ports: append([]model.Port{}, build.Ports...), Publish: build.Publish, Alias: build.Alias,
		SpecID: build.SpecID, PublishError: build.PublishError}
}

// Created は、登録して始めた結果。
type Created struct {
	Build View                    `json:"build"`
	Run   pipelineservice.RunView `json:"run"`
}

// Available は、この PaaS で基盤でのビルドが使えるか。
func (svc *BuildService) Available() bool { return svc.parts.Registry != nil }

// Create は、登録して、すぐ 1 回ビルドする。始められなければ(上限など)、登録も残さない。
func (svc *BuildService) Create(ctx context.Context, userID string, projectID string, input model.Input) (Created, error) {
	project, projectError := svc.parts.Projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return Created{}, projectError
	}
	if !svc.Available() {
		return Created{}, unavailable()
	}
	build, inputError := model.New(input)
	if inputError != nil {
		return Created{}, apperror.InvalidRequest(inputError.Error())
	}
	specs, specsError := svc.parts.Specs.List(ctx, userID, project.ID)
	if specsError != nil {
		return Created{}, specsError
	}
	for _, spec := range specs {
		if spec.Name == build.Name {
			return Created{}, apperror.Conflict("name_taken", "同じ名前の spec があります。別の名前にしてください")
		}
	}
	now := svc.clock()
	build.ID, build.ProjectID, build.UserID = ids.New(), project.ID, userID
	pipeline := pipelinemodel.Pipeline{ID: build.ID, ProjectID: project.ID, UserID: userID, Name: build.Name, Kind: pipelinemodel.KindBuild, CreatedAt: now, UpdatedAt: now}
	if createError := svc.parts.Pipelines.CreateBuiltin(ctx, pipeline); createError != nil {
		return Created{}, createError
	}
	if createError := svc.parts.Store.Create(ctx, build); createError != nil {
		svc.discard(ctx, build)
		return Created{}, apperror.Internal(createError)
	}
	run, startError := svc.parts.Pipelines.Start(ctx, userID, project.ID, build.ID)
	if startError != nil {
		svc.discard(ctx, build)
		return Created{}, startError
	}
	return Created{Build: viewOf(build), Run: run}, nil
}

// discard は、始められなかった登録を消す。
func (svc *BuildService) discard(ctx context.Context, build model.Build) {
	if removeError := svc.parts.Pipelines.RemoveBuiltin(ctx, build.UserID, build.ProjectID, build.ID); removeError != nil {
		slog.WarnContext(ctx, "始められなかったビルドの登録を消せませんでした", "build_id", build.ID, "error", removeError.Error())
	}
}

// List は、プロジェクトの登録を返す。
func (svc *BuildService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.parts.Projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	builds, listError := svc.parts.Store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	views := make([]View, 0, len(builds))
	for _, build := range builds {
		views = append(views, viewOf(build))
	}
	return views, nil
}

// Delete は、登録を解除する(組み込みのパイプラインと実行の記録が消える。作った spec と、動いているものは残る)。
func (svc *BuildService) Delete(ctx context.Context, userID string, projectID string, buildID string) error {
	// 実行の記録が消えると、掃除の手がかりが無くなる。記録できなくても、イメージが残るだけなので、解除は続ける。
	if svc.parts.Images != nil {
		if recordError := svc.parts.Images.Record(ctx); recordError != nil {
			slog.WarnContext(ctx, "push したイメージを記録できませんでした", "build_id", buildID, "error", recordError.Error())
		}
	}
	return svc.parts.Pipelines.RemoveBuiltin(ctx, userID, projectID, buildID)
}

// Run は、成功したビルドを spec に反映する見回りを、一定の間隔で動かす。ctx が終わるまで戻らない。
func (svc *BuildService) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			svc.Publish(ctx)
		}
	}
}

// Publish は、まだ反映していない成功したビルドを、spec にする。失敗は記録して画面に出し、間隔を空けて、回数を限ってやり直す。
// backend は 1 つで動く前提(複数でも、同じ名前の spec は 1 つしか作れず、同じイメージの版は足さない)。
func (svc *BuildService) Publish(ctx context.Context) {
	if !svc.Available() {
		return
	}
	builds, listError := svc.parts.Store.Unpublished(ctx, svc.clock())
	if listError != nil {
		slog.WarnContext(ctx, "反映していないビルドを読めませんでした", "error", listError.Error())
		return
	}
	for _, build := range builds {
		svc.publishOne(ctx, build)
	}
}

// publishOne は、ビルド 1 つを反映して、失敗したら記録する。
func (svc *BuildService) publishOne(ctx context.Context, build model.Build) {
	runID, output, runError := svc.parts.Store.SucceededRun(ctx, build.ID)
	if runError != nil {
		slog.WarnContext(ctx, "ビルドの結果を読めませんでした", "build_id", build.ID, "error", runError.Error())
		return
	}
	publishError := svc.publish(ctx, build, runID, output)
	if publishError == nil {
		return
	}
	slog.WarnContext(ctx, "ビルドの結果を spec にできませんでした", "build_id", build.ID, "error", publishError.Error())
	build.FailPublish(runID, reasonOf(publishError), svc.clock())
	if recordError := svc.parts.Store.Published(ctx, build); recordError != nil {
		slog.WarnContext(ctx, "反映の失敗を記録できませんでした", "build_id", build.ID, "error", recordError.Error())
	}
}

// reasonOf は、利用者に見せる失敗の理由を返す(秘密の値を含みうる内部のエラーの文は使わない)。
func reasonOf(err error) string {
	const prefix = "spec やワークロードに反映できませんでした"
	if apiError, ok := apperror.As(err); ok {
		return prefix + ": " + apiError.Message
	}
	var runtimeError *runtime.Error
	if errors.As(err, &runtimeError) && runtimeError.Message != "" {
		return prefix + ": " + runtimeError.Message
	}
	return prefix
}

// publish は、ビルド 1 つの結果を、spec の版にする。
func (svc *BuildService) publish(ctx context.Context, build model.Build, runID string, output string) error {
	build.PublishedRunID, build.PublishError = runID, ""
	digest, ok := model.Digest(output)
	if !ok {
		build.PublishError = "ビルドの結果(digest)を読めませんでした。もう一度ビルドしてください"
		return svc.parts.Store.Published(ctx, build)
	}
	repositoryName := registrymodel.Repository(build.ProjectID, build.ID)
	image := svc.parts.Registry.PullImage(repositoryName, digest)
	if rebuilt, rebuildError := svc.finishRebuild(ctx, build, image, model.Commit(output)); rebuildError != nil {
		return rebuildError
	} else if rebuilt {
		return svc.parts.Store.Published(ctx, build)
	}
	if build.SpecID != "" {
		// spec を使うワークロードも、新しいイメージに入れ替わる。
		if pushError := svc.parts.Specs.PushImage(ctx, build.UserID, build.ProjectID, build.SpecID, specmodel.Pushed{Image: image, Commit: model.Commit(output)}); pushError != nil {
			return pushError
		}
		return svc.parts.Store.Published(ctx, build)
	}
	content := runtime.SpecInput{Image: image}
	for _, port := range build.Ports {
		content.Ports = append(content.Ports, runtime.Port{Name: port.Name, Port: port.Port, Protocol: port.Protocol})
	}
	// Env は、spec を初めて作るときにだけ入れる(後で利用者が変えた値は、イメージの入れ替えでは変わらない)。
	if port, ok := build.ListenPort(); ok {
		content.Env = []runtime.EnvVarInput{{Name: "PORT", Value: port}}
	}
	view, createError := svc.parts.Specs.Create(ctx, build.UserID, build.ProjectID, build.Name, content)
	var apiError *apperror.Error
	switch {
	case createError == nil:
		build.SpecID = view.ID
		if markError := svc.parts.Specs.MarkBuilt(ctx, view.ID, model.Commit(output)); markError != nil {
			slog.WarnContext(ctx, "版の commit を記録できませんでした", "build_id", build.ID, "error", markError.Error())
		}
		svc.expose(ctx, &build)
	case errors.As(createError, &apiError) && apiError.Code == "name_taken":
		existing, adoptError := svc.adopt(ctx, build, repositoryName)
		if adoptError != nil {
			return adoptError
		}
		if existing == nil {
			build.PublishError = "同じ名前の spec があるので、作れませんでした"
			break
		}
		build.SpecID = existing.ID
		// 前の回が、spec を作った後のどこで止まったかは分からないので、公開の状態を見て、足りない所だけを行う。
		if resumeError := svc.resume(ctx, &build, *existing); resumeError != nil {
			return resumeError
		}
	default:
		return createError
	}
	return svc.parts.Store.Published(ctx, build)
}

// adopt は、同じ名前の spec が、このビルドのイメージを指していれば(作った後に記録できずに止まった)、それを返す。違えば nil。
func (svc *BuildService) adopt(ctx context.Context, build model.Build, repositoryName string) (*specservice.View, error) {
	specs, listError := svc.parts.Specs.List(ctx, build.UserID, build.ProjectID)
	if listError != nil {
		return nil, listError
	}
	for _, spec := range specs {
		if spec.Name == build.Name && strings.HasPrefix(spec.Image, svc.parts.Registry.PullImage(repositoryName, "")) {
			return &spec, nil
		}
	}
	return nil, nil //nolint:nilnil // 無いことは、エラーではない
}

// unavailable は、この PaaS で基盤でのビルドが使えないときのエラー。
func unavailable() error {
	return apperror.Conflict("build_unavailable", "この PaaS では、リポジトリからのビルドを使えません")
}

// convert は、保存先のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.NotFound()
	}
	return apperror.Internal(err)
}
