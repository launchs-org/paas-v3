// Package service は、ジョブの作成、変更、今すぐの実行、予定の見回り、終わった実行の記録とログの保存を組み立てる。
// runtime の job は「1 回の実行」だけなので、予定は PaaS が DB に持ち、時刻になったら、ワークロードの今の Spec を写して runtime に job を作る。
package service

import (
	"context"
	"time"

	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"

	"github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/job/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// JobStore は、ジョブと実行の保存先(repository が満たす)。
type JobStore interface {
	Create(ctx context.Context, job model.Job) error
	Update(ctx context.Context, job model.Job) error
	Find(ctx context.Context, projectID string, jobID string) (model.Job, bool, error)
	FindByID(ctx context.Context, jobID string) (model.Job, error)
	List(ctx context.Context, projectID string) ([]repository.Listed, error)
	Due(ctx context.Context, now time.Time, limit int) ([]model.Job, error)
	Delete(ctx context.Context, jobID string) error
	SharedVolumeNames(ctx context.Context, projectID string) (map[string]bool, error)
	RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error
	Advance(ctx context.Context, jobID string, due time.Time, next time.Time, run model.Run) (model.Run, bool, error)
	InsertManual(ctx context.Context, run model.Run) error
	DeleteQueued(ctx context.Context, runID string) error
	FindRun(ctx context.Context, jobID string, runID string) (model.Run, error)
	ListRuns(ctx context.Context, jobID string, limit int) ([]model.Run, error)
	ListProjectRuns(ctx context.Context, projectID string, limit int) ([]model.Run, error)
	LastRuns(ctx context.Context, projectID string) (map[string]model.Run, error)
	Open(ctx context.Context, staleBefore time.Time, limit int) ([]model.Run, error)
	MarkStarting(ctx context.Context, runID string, cpuMillis int, memoryMB int) (bool, error)
	MarkRunning(ctx context.Context, runID string, runtimeID string) (bool, error)
	Touch(ctx context.Context, runID string) error
	Finish(ctx context.Context, runID string, result repository.Result) (bool, error)
	SaveLogs(ctx context.Context, runID string, logs string, truncated bool) error
	Logs(ctx context.Context, runID string) (string, error)
	MarkCleaned(ctx context.Context, runID string) error
	Prune(ctx context.Context, jobID string, keep int) error
	UnfinishedRuns(ctx context.Context, jobID string) ([]model.Run, error)
}

// RuntimeAPI は、ジョブが使う runtime の API(runtime.Client が満たす)。
type RuntimeAPI interface {
	CreateWorkload(ctx context.Context, tenantID string, request runtime.CreateWorkloadRequest) (runtime.Workload, error)
	ListWorkloads(ctx context.Context, tenantID string) ([]runtime.Workload, error)
	GetWorkload(ctx context.Context, workloadID string) (runtime.Workload, error)
	GetSpec(ctx context.Context, workloadID string, version int) (runtime.Spec, error)
	DeleteWorkload(ctx context.Context, workloadID string) error
	WorkloadLogs(ctx context.Context, workloadID string, query runtime.LogQuery) (runtime.LogPage, error)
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

// ProjectLookup は、持ち主を確かめずにプロジェクトを引く(見回りが使う。project の repository が満たす)。
type ProjectLookup interface {
	FindByID(ctx context.Context, projectID string) (projectmodel.Project, error)
}

// JobService は、ジョブの手順を持つ。
type JobService struct {
	// store は、ジョブと実行の保存先。
	store JobStore
	// runtime は、runtime の API。
	runtime RuntimeAPI
	// specs は、起動する spec。
	specs SpecSource
	// projects は、持ち主の確認。lookup は、見回りが使うプロジェクトの引き当て。
	projects ProjectGuard
	lookup   ProjectLookup
	// gate は、利用者の上限の行のロック。
	gate quotamodel.Gate
	// clock は、今の時刻。
	clock func() time.Time
	// registry は、PaaS のレジストリ。
	registry *registrymodel.Registry
}

// Parts は、サービスが使う部品(引数の数を抑えるためにまとめる)。
type Parts struct {
	// Store 以下は、各部品。
	Store    JobStore
	Runtime  RuntimeAPI
	Specs    SpecSource
	Projects ProjectGuard
	Lookup   ProjectLookup
	Gate     quotamodel.Gate
	// Registry は、PaaS のレジストリ(イメージを取る認証情報を足す)。無ければ nil。
	Registry *registrymodel.Registry
}

// NewJobService は、サービスを作る。
func NewJobService(parts Parts, clock func() time.Time) *JobService {
	return &JobService{store: parts.Store, runtime: parts.Runtime, specs: parts.Specs, projects: parts.Projects, lookup: parts.Lookup, gate: parts.Gate, registry: parts.Registry, clock: clock}
}
