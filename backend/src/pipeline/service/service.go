// Package service は、パイプラインの定義と実行の手順を組み立てる。
package service

import (
	"context"
	"errors"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/pipeline/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// Plan は、1 回の実行の内容: runtime に送る要求、step の記録、確保する量。
type Plan struct {
	Request     runtime.CreatePipelineRequest
	Steps       []model.RunStep
	CPUMillis   int
	MemoryMB    int
	WorkspaceMB int
}

// BuiltinPlanner は、組み込みの定義の実行の内容を組み立てる(platformbuild が満たす)。
type BuiltinPlanner interface {
	Plan(ctx context.Context, pipeline model.Pipeline) (Plan, error)
}

// Store は、定義と実行の保存先(repository が満たす)。
type Store interface {
	Create(ctx context.Context, pipeline model.Pipeline) error
	Update(ctx context.Context, pipeline model.Pipeline) error
	Find(ctx context.Context, projectID string, pipelineID string) (model.Pipeline, error)
	List(ctx context.Context, projectID string) ([]model.Pipeline, error)
	Delete(ctx context.Context, pipelineID string) error
	SharedVolumeNames(ctx context.Context, projectID string) (map[string]bool, error)
	RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error

	InsertRun(ctx context.Context, run model.Run, request []byte) (model.Run, error)
	Request(ctx context.Context, runID string) ([]byte, error)
	DeleteQueued(ctx context.Context, runID string) error
	FindRun(ctx context.Context, pipelineID string, runID string) (model.Run, error)
	ListRuns(ctx context.Context, pipelineID string, limit int) ([]model.Run, error)
	LastRuns(ctx context.Context, projectID string) (map[string]model.Run, error)
	Open(ctx context.Context, staleBefore time.Time, limit int) ([]model.Run, error)
	UnfinishedRuns(ctx context.Context, pipelineID string) ([]model.Run, error)
	MarkStarting(ctx context.Context, runID string) (bool, error)
	Touch(ctx context.Context, runID string) error
	Record(ctx context.Context, run model.Run, from []string) (bool, error)
	MarkCleaned(ctx context.Context, runID string) error
	Prune(ctx context.Context, pipelineID string, keep int) error
}

// RuntimeAPI は、パイプラインが使う runtime の API(runtime.Client が満たす)。
type RuntimeAPI interface {
	CreatePipeline(ctx context.Context, tenantID string, request runtime.CreatePipelineRequest) (runtime.Pipeline, error)
	ListPipelines(ctx context.Context, tenantID string) ([]runtime.Pipeline, error)
	GetPipeline(ctx context.Context, pipelineID string) (runtime.Pipeline, error)
	DeletePipeline(ctx context.Context, pipelineID string) error
	TenantLogs(ctx context.Context, tenantID string, query runtime.LogQuery) (runtime.LogPage, error)
}

// SpecSource は、起動する spec の名前と中身の読み出し(spec の service が満たす)。
type SpecSource interface {
	Content(ctx context.Context, projectID string, specID string) (string, runtime.SpecInput, error)
}

// ProjectGuard は、プロジェクトが自分のもので使える状態かの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// ProjectLookup は、持ち主を確かめずにプロジェクトを引く(見回りが使う)。
type ProjectLookup interface {
	FindByID(ctx context.Context, projectID string) (projectmodel.Project, error)
}

// PipelineService は、パイプラインの手順を持つ。
type PipelineService struct {
	// store は、保存先。runtime は、runtime の API。specs は、起動する spec。
	store   Store
	runtime RuntimeAPI
	specs   SpecSource
	// projects は、持ち主の確認。lookup は、見回りが使うプロジェクトの引き当て。
	projects ProjectGuard
	lookup   ProjectLookup
	// gate は、利用者の上限の行のロック。box は、runtime に送る内容の暗号化。
	gate quotamodel.Gate
	box  *secretbox.Box
	// clock は、今の時刻。
	clock func() time.Time
	// builtin は、組み込みの定義の組み立て。registry は、PaaS のレジストリ。
	builtin  BuiltinPlanner
	registry *registrymodel.Registry
}

// Parts は、サービスが使う部品(引数の数を抑えるためにまとめる)。
type Parts struct {
	// Store 以下は、各部品。
	Store    Store
	Runtime  RuntimeAPI
	Specs    SpecSource
	Projects ProjectGuard
	Lookup   ProjectLookup
	Gate     quotamodel.Gate
	Box      *secretbox.Box
	// Builtin は、組み込みの定義の組み立て。Registry は、PaaS のレジストリ。どちらも、基盤でのビルドが無ければ nil。
	Builtin  BuiltinPlanner
	Registry *registrymodel.Registry
}

// NewPipelineService は、サービスを作る。
func NewPipelineService(parts Parts, clock func() time.Time) *PipelineService {
	return &PipelineService{store: parts.Store, runtime: parts.Runtime, specs: parts.Specs, projects: parts.Projects, lookup: parts.Lookup,
		gate: parts.Gate, box: parts.Box, builtin: parts.Builtin, registry: parts.Registry, clock: clock}
}

// convert は、保存先のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, repository.ErrSpecGone):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrNameTaken):
		return apperror.Conflict("name_taken", "同じ名前のパイプラインがすでにあります")
	case errors.Is(err, repository.ErrTooMany):
		return apperror.Conflict("pipeline_limit", "パイプラインの数が上限(50)に達しています")
	case errors.Is(err, repository.ErrRunInFlight):
		return apperror.Conflict("pipeline_running", "前の回がまだ動いています。完了してからやり直してください")
	default:
		if _, ok := apperror.As(err); ok {
			return err
		}
		return apperror.Internal(err)
	}
}
