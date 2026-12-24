package service

import (
	"context"
	"time"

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
}

// buildView は、runtime の Workload と Spec と Route から、画面に出す形を作る。
func (svc *WorkloadService) buildView(workload runtime.Workload, spec runtime.Spec, routes []runtime.Route) View {
	view := View{ID: workload.ID, Name: workload.Name, Image: spec.Image, Status: model.DisplayStatus(workload.Status), RuntimeStatus: workload.Status,
		ReadyCount: workload.ReadyCount, SpecVersion: workload.SpecVersion, ObservedSpecVersion: workload.ObservedSpecVersion,
		Ports: nonNilPorts(spec.Ports), Mounts: nonNilMounts(spec.Mounts), Command: nonNilStrings(spec.Command), Args: nonNilStrings(spec.Args),
		HealthCheck: spec.HealthCheck, URLs: []string{}, EnvNames: []string{}, FilePaths: []string{}, Problems: []model.Problem{}, CreatedAt: workload.CreatedAt}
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

// viewOf は、runtime の Workload の View を、Spec と Route を読んで作る。
func (svc *WorkloadService) viewOf(ctx context.Context, workload runtime.Workload, routes []runtime.Route) (View, error) {
	spec, specError := svc.runtime.GetSpec(ctx, workload.ID, workload.SpecVersion)
	if specError != nil {
		return View{}, runtime.ToAppError(specError)
	}
	return svc.buildView(workload, spec, routes), nil
}
