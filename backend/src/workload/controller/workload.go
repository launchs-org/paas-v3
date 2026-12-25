// Package controller は、ワークロードの API の入口を持つ。
package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/base/period"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
	"github.com/launchs-org/paas-v3/src/workload/service"
)

// WorkloadUseCase は、controller が使う手順(service が満たす)。
type WorkloadUseCase interface {
	Create(ctx context.Context, userID string, projectID string, input service.CreateInput) (service.View, error)
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Get(ctx context.Context, userID string, projectID string, workloadID string) (service.View, error)
	Update(ctx context.Context, userID string, projectID string, workloadID string, change model.SpecChange) (service.View, error)
	Values(ctx context.Context, userID string, projectID string, workloadID string) (runtime.SpecInput, error)
	Scale(ctx context.Context, userID string, projectID string, workloadID string, count int) (service.View, error)
	Stop(ctx context.Context, userID string, projectID string, workloadID string) (service.View, error)
	Start(ctx context.Context, userID string, projectID string, workloadID string, count int) (service.View, error)
	Restart(ctx context.Context, userID string, projectID string, workloadID string) (service.View, error)
	Delete(ctx context.Context, userID string, projectID string, workloadID string) error
	SetLabels(ctx context.Context, userID string, projectID string, workloadID string, names []string) (service.View, error)
	Versions(ctx context.Context, userID string, projectID string, workloadID string) ([]service.Version, error)
	Rollback(ctx context.Context, userID string, projectID string, workloadID string, version int) (service.View, error)
	Instances(ctx context.Context, userID string, projectID string, workloadID string) ([]runtime.Instance, error)
	History(ctx context.Context, userID string, projectID string, workloadID string) (service.History, error)
	Usage(ctx context.Context, userID string, projectID string, workloadID string, length time.Duration) (runtime.Usage, error)
}

// WorkloadController は、ワークロードの API の入口。
type WorkloadController struct {
	// useCase は、手順。
	useCase WorkloadUseCase
}

// NewWorkloadController は、controller を作る。
func NewWorkloadController(useCase WorkloadUseCase) *WorkloadController {
	return &WorkloadController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *WorkloadController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/workloads"
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("GET "+base+"/{workload_id}", ctrl.get)
	route("PATCH "+base+"/{workload_id}", ctrl.update)
	route("DELETE "+base+"/{workload_id}", ctrl.remove)
	route("GET "+base+"/{workload_id}/values", ctrl.values)
	route("PUT "+base+"/{workload_id}/labels", ctrl.labels)
	route("PUT "+base+"/{workload_id}/count", ctrl.scale)
	route("POST "+base+"/{workload_id}/stop", ctrl.stop)
	route("POST "+base+"/{workload_id}/start", ctrl.start)
	route("POST "+base+"/{workload_id}/restart", ctrl.restart)
	route("GET "+base+"/{workload_id}/versions", ctrl.versions)
	route("POST "+base+"/{workload_id}/rollback", ctrl.rollback)
	route("GET "+base+"/{workload_id}/instances", ctrl.instances)
	route("GET "+base+"/{workload_id}/history", ctrl.history)
	route("GET "+base+"/{workload_id}/usage", ctrl.usage)
}

// scope は、要求の利用者とパスの ID。
type scope struct {
	userID     string
	projectID  string
	workloadID string
}

// scopeOf は、要求から利用者とパスの ID を取り出す。
func scopeOf(request *http.Request) (scope, error) {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return scope{}, userError
	}
	return scope{userID: user.ID, projectID: request.PathValue("project_id"), workloadID: request.PathValue("workload_id")}, nil
}

// createBody は、ワークロードを作る本文。
type createBody struct {
	Name        string               `json:"name"`
	Image       string               `json:"image"`
	CPU         float64              `json:"cpu"`
	MemoryMB    int                  `json:"memory_mb"`
	Count       *int                 `json:"count"`
	Command     []string             `json:"command"`
	Args        []string             `json:"args"`
	Env         []model.EnvPatch     `json:"env"`
	Files       []model.FilePatch    `json:"files"`
	Ports       []runtime.Port       `json:"ports"`
	Mounts      []runtime.Mount      `json:"mounts"`
	HealthCheck *runtime.HealthCheck `json:"health_check"`
}

// toInput は、本文を service の入力にする。
func (body createBody) toInput() service.CreateInput {
	spec := runtime.SpecInput{Image: body.Image, Command: body.Command, Args: body.Args, Ports: body.Ports, Mounts: body.Mounts, HealthCheck: body.HealthCheck,
		Resources: &runtime.Resources{CPUMillis: model.CoresToMillis(body.CPU), MemoryMiB: body.MemoryMB}}
	for _, item := range body.Env {
		value := ""
		if item.Value != nil {
			value = *item.Value
		}
		spec.Env = append(spec.Env, runtime.EnvVarInput{Name: item.Name, Value: value, Secret: item.Secret})
	}
	for _, item := range body.Files {
		content := ""
		if item.Content != nil {
			content = *item.Content
		}
		spec.Files = append(spec.Files, runtime.FileInput{Path: item.Path, Content: content, Secret: item.Secret})
	}
	count := 1
	if body.Count != nil {
		count = *body.Count
	}
	return service.CreateInput{Name: body.Name, Spec: spec, Count: count}
}

// create は、ワークロードを作る(202)。
func (ctrl *WorkloadController) create(writer http.ResponseWriter, request *http.Request) error {
	var body createBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, createError := ctrl.useCase.Create(request.Context(), current.userID, current.projectID, body.toInput())
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// list は、ワークロードの一覧を返す。
func (ctrl *WorkloadController) list(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	views, listError := ctrl.useCase.List(request.Context(), current.userID, current.projectID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// get は、ワークロードを 1 つ返す。
func (ctrl *WorkloadController) get(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, getError := ctrl.useCase.Get(request.Context(), current.userID, current.projectID, current.workloadID)
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// update は、Spec を変えて反映する(202)。
func (ctrl *WorkloadController) update(writer http.ResponseWriter, request *http.Request) error {
	var change model.SpecChange
	if decodeError := httpx.DecodeJSON(request, &change); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, updateError := ctrl.useCase.Update(request.Context(), current.userID, current.projectID, current.workloadID, change)
	if updateError != nil {
		return updateError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// remove は、ワークロードを消す(202)。
func (ctrl *WorkloadController) remove(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), current.userID, current.projectID, current.workloadID); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// valuesBody は、値を読む専用の API の応答。秘密の値を含む。
type valuesBody struct {
	Env   []runtime.EnvVarInput `json:"env"`
	Files []runtime.FileInput   `json:"files"`
}

// values は、環境変数と設定ファイルを、値も含めて返す。キャッシュさせない。
func (ctrl *WorkloadController) values(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	spec, valuesError := ctrl.useCase.Values(request.Context(), current.userID, current.projectID, current.workloadID)
	if valuesError != nil {
		return valuesError
	}
	body := valuesBody{Env: spec.Env, Files: spec.Files}
	if body.Env == nil {
		body.Env = []runtime.EnvVarInput{}
	}
	if body.Files == nil {
		body.Files = []runtime.FileInput{}
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, body)
}

// scale は、台数を変える。
func (ctrl *WorkloadController) scale(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Count int `json:"count"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, scaleError := ctrl.useCase.Scale(request.Context(), current.userID, current.projectID, current.workloadID, body.Count)
	if scaleError != nil {
		return scaleError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// labels は、利用者のラベルを置き換える。
func (ctrl *WorkloadController) labels(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Labels []string `json:"labels"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, labelError := ctrl.useCase.SetLabels(request.Context(), current.userID, current.projectID, current.workloadID, body.Labels)
	if labelError != nil {
		return labelError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// stop は、止める。
func (ctrl *WorkloadController) stop(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, stopError := ctrl.useCase.Stop(request.Context(), current.userID, current.projectID, current.workloadID)
	if stopError != nil {
		return stopError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// start は、止めていたものをもう一度始める。
func (ctrl *WorkloadController) start(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Count int `json:"count"`
	}
	if decodeError := httpx.DecodeOptionalJSON(request, &body); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, startError := ctrl.useCase.Start(request.Context(), current.userID, current.projectID, current.workloadID, body.Count)
	if startError != nil {
		return startError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// restart は、起動し直す。
func (ctrl *WorkloadController) restart(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, restartError := ctrl.useCase.Restart(request.Context(), current.userID, current.projectID, current.workloadID)
	if restartError != nil {
		return restartError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// versions は、版の履歴を返す。
func (ctrl *WorkloadController) versions(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	versions, versionsError := ctrl.useCase.Versions(request.Context(), current.userID, current.projectID, current.workloadID)
	if versionsError != nil {
		return versionsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": versions})
}

// rollback は、古い版に戻す。
func (ctrl *WorkloadController) rollback(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Version int `json:"version"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	view, rollbackError := ctrl.useCase.Rollback(request.Context(), current.userID, current.projectID, current.workloadID, body.Version)
	if rollbackError != nil {
		return rollbackError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// instances は、動いているコンテナの一覧を返す。
func (ctrl *WorkloadController) instances(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	instances, instancesError := ctrl.useCase.Instances(request.Context(), current.userID, current.projectID, current.workloadID)
	if instancesError != nil {
		return instancesError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": instances})
}

// history は、状態の履歴を返す。
func (ctrl *WorkloadController) history(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	history, historyError := ctrl.useCase.History(request.Context(), current.userID, current.projectID, current.workloadID)
	if historyError != nil {
		return historyError
	}
	return httpx.WriteJSON(writer, http.StatusOK, history)
}

// usage は、CPU とメモリの使用量を返す。range は、直前のどれだけを見るか。
func (ctrl *WorkloadController) usage(writer http.ResponseWriter, request *http.Request) error {
	current, scopeError := scopeOf(request)
	if scopeError != nil {
		return scopeError
	}
	length, periodError := period.Parse(request.URL.Query().Get("range"))
	if periodError != nil {
		return periodError
	}
	usage, usageError := ctrl.useCase.Usage(request.Context(), current.userID, current.projectID, current.workloadID, length)
	if usageError != nil {
		return usageError
	}
	return httpx.WriteJSON(writer, http.StatusOK, usage)
}
