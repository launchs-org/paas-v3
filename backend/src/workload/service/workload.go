// Package service は、ワークロードの作成、変更、台数、削除、版、状態の読み出しを組み立てる。
package service

import (
	"context"
	"time"

	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"

	"github.com/launchs-org/paas-v3/src/base/secretbox"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/repository"
)

// WorkloadStore は、台帳の読み出しと Spec の保存(repository が満たす)。
type WorkloadStore interface {
	Find(ctx context.Context, projectID string, workloadID string) (repository.Entry, error)
	FindByName(ctx context.Context, projectID string, name string) (repository.Entry, error)
	List(ctx context.Context, projectID string) ([]repository.Entry, error)
	SaveSpec(ctx context.Context, workloadID string, version int, ciphertext []byte) error
	LoadSpec(ctx context.Context, workloadID string, version int) ([]byte, error)
	OriginsOf(ctx context.Context, projectID string) (map[string]repository.OriginRecord, error)
	Labels(ctx context.Context, workloadID string) ([]string, error)
	SetLabels(ctx context.Context, workloadID string, labels []string) error
}

// TemplateInfo は、テンプレートの定義から、ワークロードの元の情報を引く(テンプレートの registry が満たす)。
type TemplateInfo interface {
	// Describe は、テンプレートの名前と、そのワークロードがデータベースかを返す(テンプレートが無ければ found が false)。
	// applyName は、適用したときの公開名で、同じテンプレートを 2 回入れたときにワークロードの名前の前に付く。
	Describe(templateID string, applyName string, workloadName string) (name string, database bool, found bool)
}

// WorkloadAPI は、ワークロードが使う runtime の API(runtime.Client が満たす)。
type WorkloadAPI interface {
	CreateWorkload(ctx context.Context, tenantID string, request runtime.CreateWorkloadRequest) (runtime.Workload, error)
	ListWorkloads(ctx context.Context, tenantID string) ([]runtime.Workload, error)
	GetWorkload(ctx context.Context, workloadID string) (runtime.Workload, error)
	ScaleWorkload(ctx context.Context, workloadID string, count int) (runtime.Workload, error)
	DeleteWorkload(ctx context.Context, workloadID string) error
	RestartWorkload(ctx context.Context, workloadID string) (runtime.Workload, error)
	RollbackWorkload(ctx context.Context, workloadID string, version int) (runtime.Workload, error)
	CreateSpec(ctx context.Context, workloadID string, spec runtime.SpecInput) (runtime.Workload, error)
	ListSpecs(ctx context.Context, workloadID string) ([]runtime.Spec, error)
	GetSpec(ctx context.Context, workloadID string, version int) (runtime.Spec, error)
	ListInstances(ctx context.Context, workloadID string) ([]runtime.Instance, error)
	ListEvents(ctx context.Context, workloadID string, limit int) ([]runtime.WorkloadEvent, error)
	ListInstanceExits(ctx context.Context, workloadID string, limit int) ([]runtime.InstanceExit, error)
	ListRoutes(ctx context.Context, tenantID string) ([]runtime.Route, error)
	WorkloadUsage(ctx context.Context, workloadID string, since time.Time) (runtime.Usage, error)
}

// ProjectGuard は、プロジェクトが自分のもので使える状態かの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// WorkloadService は、ワークロードの手順を持つ。
type WorkloadService struct {
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// runtime は、runtime の API。
	runtime WorkloadAPI
	// store は、台帳と Spec の保存先。
	store WorkloadStore
	// gate は、上限の行のロック。
	gate quotamodel.Gate
	// box は、Spec の暗号化。
	box *secretbox.Box
	// urlScheme と appDomain は、公開 URL の組み立てに使う。
	urlScheme string
	// templates は、テンプレートの定義(元の名前と、データベースかの判断)。
	templates TemplateInfo
	// clock は、今の時刻(使用量の期間に使う)。
	clock func() time.Time
	// registry は、PaaS のレジストリ。
	registry *registrymodel.Registry
}

// Settings は、サービスの設定(暗号化の道具と、公開 URL の形)。
type Settings struct {
	// Clock は、今の時刻。
	Clock func() time.Time
	// Box は、Spec の暗号化。URLScheme は、公開 URL の http か https。
	Box       *secretbox.Box
	URLScheme string
	// Templates は、テンプレートの定義。
	Templates TemplateInfo
	// Registry は、PaaS のレジストリ(イメージを取る認証情報を足す)。無ければ nil。
	Registry *registrymodel.Registry
}

// NewWorkloadService は、サービスを作る。
func NewWorkloadService(projects ProjectGuard, api WorkloadAPI, store WorkloadStore, gate quotamodel.Gate, settings Settings) *WorkloadService {
	return &WorkloadService{projects: projects, runtime: api, store: store, gate: gate, box: settings.Box, urlScheme: settings.URLScheme, templates: settings.Templates, clock: settings.Clock, registry: settings.Registry}
}
