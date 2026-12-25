package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// View は、画面に出すワークロード 1 つ。runtime の状態を、初心者向けの状態と説明に直したもの。
type View struct {
	// ID は、runtime の ID。
	ID string `json:"id"`
	// Name は、名前。
	Name string `json:"name"`
	// Image は、イメージ。
	Image string `json:"image"`
	// Status は、preparing、running、problem、stopped、deleting。
	Status string `json:"status"`
	// RuntimeStatus は、runtime の状態(詳しい人向け)。
	RuntimeStatus string `json:"runtime_status"`
	// Count は、あるべき台数。ReadyCount は、動いている数。
	Count      int `json:"count"`
	ReadyCount int `json:"ready_count"`
	// SpecVersion は、今の版。ObservedSpecVersion は、全台への反映が終わった版(まだ無ければ null)。
	SpecVersion         int  `json:"spec_version"`
	ObservedSpecVersion *int `json:"observed_spec_version"`
	// Reflected は、今の版の反映が終わって動いているか(画面の「反映できました」の判断)。
	Reflected bool `json:"reflected"`
	// CPU はコアの数、MemoryMB はメモリ(MB)。
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// Ports は、ポート(サービス)。Mounts は、つないだボリューム。
	Ports  []runtime.Port  `json:"ports"`
	Mounts []runtime.Mount `json:"mounts"`
	// Command と Args は、起動のコマンドと引数。
	Command []string `json:"command"`
	Args    []string `json:"args"`
	// HealthCheck は、ヘルスチェック。
	HealthCheck *runtime.HealthCheck `json:"health_check"`
	// EnvNames と FilePaths は、環境変数の名前と設定ファイルの場所(値と中身は含めない。値は /values だけが返す)。
	EnvNames  []string `json:"env_names"`
	FilePaths []string `json:"file_paths"`
	// URLs は、このワークロードに向いた公開 URL。
	URLs []string `json:"urls"`
	// InternalAddress は、同じプロジェクトの中から呼ぶアドレス(ポートが無ければ空)。
	InternalAddress string `json:"internal_address"`
	// Problems は、うまく動いていない理由の説明。
	Problems []model.Problem `json:"problems"`
	// CreatedAt は、作った時刻。
	CreatedAt time.Time `json:"created_at"`
	// Origin は、どこから作ったか(GitHub、テンプレート、イメージ)。作ったときの記録で決める。
	Origin model.Origin `json:"origin"`
	// Database は、テンプレートの定義でデータベースとされたワークロードか。
	Database bool `json:"database"`
	// Labels は、システムのラベルと、利用者のラベル。
	Labels []model.Label `json:"labels"`
	// LastReflectedAt は、最後に反映が済んだ版を作った時刻(runtime が反映の時刻を持たないので、その版を送った時刻)。まだ反映が済んでいなければ null。
	LastReflectedAt *time.Time `json:"last_reflected_at"`
}

// buildView は、runtime の Workload と Spec と Route から、画面に出す形を作る。
func (svc *WorkloadService) buildView(workload runtime.Workload, spec runtime.Spec, routes []runtime.Route) View {
	view := View{ID: workload.ID, Name: workload.Name, Image: spec.Image, Status: model.DisplayStatus(workload.Status), RuntimeStatus: workload.Status,
		ReadyCount: workload.ReadyCount, SpecVersion: workload.SpecVersion, ObservedSpecVersion: workload.ObservedSpecVersion,
		Ports: nonNilPorts(spec.Ports), Mounts: nonNilMounts(spec.Mounts), Command: nonNilStrings(spec.Command), Args: nonNilStrings(spec.Args),
		HealthCheck: spec.HealthCheck, URLs: []string{}, EnvNames: []string{}, FilePaths: []string{}, Problems: []model.Problem{}, CreatedAt: workload.CreatedAt,
		Origin: model.ImageOrigin()}
	for _, env := range spec.Env {
		view.EnvNames = append(view.EnvNames, env.Name)
	}
	for _, file := range spec.Files {
		view.FilePaths = append(view.FilePaths, file.Path)
	}
	if workload.Count != nil {
		view.Count = *workload.Count
	}
	if spec.Resources != nil {
		view.CPU = model.MillisToCores(spec.Resources.CPUMillis)
		view.MemoryMB = spec.Resources.MemoryMiB
	}
	if workload.InternalAddress != nil {
		view.InternalAddress = *workload.InternalAddress
	}
	view.Reflected = workload.Status == "running" && workload.ObservedSpecVersion != nil && *workload.ObservedSpecVersion == workload.SpecVersion
	for _, reason := range workload.Reasons {
		view.Problems = append(view.Problems, model.Explain(reason.Code))
	}
	for _, route := range routes {
		if route.WorkloadID == workload.ID && route.Status != "deleting" {
			view.URLs = append(view.URLs, svc.publicURL(route.Host, route.Path))
		}
	}
	return view
}

// publicURL は、公開 URL を組み立てる。
func (svc *WorkloadService) publicURL(host string, path string) string {
	if path == "/" {
		return svc.urlScheme + "://" + host + "/"
	}
	return svc.urlScheme + "://" + host + path
}

// nonNilPorts 以下は、JSON で null ではなく空の配列を返すための補助。
func nonNilPorts(items []runtime.Port) []runtime.Port {
	if items == nil {
		return []runtime.Port{}
	}
	return items
}

// nonNilMounts は、null でなく空の配列にする。
func nonNilMounts(items []runtime.Mount) []runtime.Mount {
	if items == nil {
		return []runtime.Mount{}
	}
	return items
}

// nonNilStrings は、null でなく空の配列にする。
func nonNilStrings(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

// originsOf は、プロジェクトのワークロードの元を、ワークロードの ID ごとに返す(記録の無いものは入らない)。
// 元は表示のためだけなので、読めなくても画面は出す(イメージから作ったものとして扱い、ログに残す)。
func (svc *WorkloadService) originsOf(ctx context.Context, projectID string) map[string]originInfo {
	records, readError := svc.store.OriginsOf(ctx, projectID)
	if readError != nil {
		slog.WarnContext(ctx, "ワークロードの元を読めませんでした", "project_id", projectID, "error", readError.Error())
		return nil
	}
	origins := map[string]originInfo{}
	for workloadID, record := range records {
		switch {
		case record.Repository != "":
			origins[workloadID] = originInfo{origin: model.Origin{Kind: model.OriginGitHub, Repository: record.Repository}}
		case record.TemplateID != "":
			origin := model.Origin{Kind: model.OriginTemplate, TemplateID: record.TemplateID, TemplateName: record.TemplateID}
			info := originInfo{origin: origin}
			if svc.templates != nil {
				if name, database, found := svc.templates.Describe(record.TemplateID, record.ApplyName, record.WorkloadName); found {
					info.origin.TemplateName, info.database = name, database
				}
			}
			origins[workloadID] = info
		}
	}
	return origins
}

// originInfo は、ワークロードの元と、データベースかの判断。
type originInfo struct {
	origin   model.Origin
	database bool
}

// viewOf は、runtime の Workload の View を、Spec と Route を読んで作る。元は、プロジェクトの記録から引く。
func (svc *WorkloadService) viewOf(ctx context.Context, projectID string, workload runtime.Workload, routes []runtime.Route) (View, error) {
	return svc.viewWith(ctx, workload, routes, svc.originsOf(ctx, projectID))
}

// viewWith は、元を引いた結果(一覧では 1 回だけ引く)を受けて View を作る。
func (svc *WorkloadService) viewWith(ctx context.Context, workload runtime.Workload, routes []runtime.Route, origins map[string]originInfo) (View, error) {
	spec, specError := svc.runtime.GetSpec(ctx, workload.ID, workload.SpecVersion)
	if specError != nil {
		return View{}, runtime.ToAppError(specError)
	}
	view := svc.buildView(workload, spec, routes)
	if info, found := origins[workload.ID]; found {
		view.Origin, view.Database = info.origin, info.database
	}
	view.LastReflectedAt = svc.reflectedAt(ctx, workload, spec)
	labels, labelError := svc.store.Labels(ctx, workload.ID)
	if labelError != nil {
		return View{}, apperror.Internal(labelError)
	}
	view.Labels = model.LabelsFor(view.Origin, view.Database, len(view.URLs) > 0, labels)
	return view, nil
}

// reflectedAt は、最後に反映が済んだ版を作った時刻を返す(まだ無ければ nil)。
func (svc *WorkloadService) reflectedAt(ctx context.Context, workload runtime.Workload, current runtime.Spec) *time.Time {
	if workload.ObservedSpecVersion == nil {
		return nil
	}
	if *workload.ObservedSpecVersion == current.Version {
		created := current.CreatedAt
		return &created
	}
	observed, getError := svc.runtime.GetSpec(ctx, workload.ID, *workload.ObservedSpecVersion)
	if getError != nil {
		return nil
	}
	created := observed.CreatedAt
	return &created
}
