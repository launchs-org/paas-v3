// Package controller は、パイプラインの API の入口(定義、実行、中止、step のログ)を持つ。
package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/pipeline/service"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// PipelineUseCase は、controller が使う手順(service が満たす)。
type PipelineUseCase interface {
	Create(ctx context.Context, userID string, projectID string, input model.Input) (service.PipelineView, error)
	List(ctx context.Context, userID string, projectID string) ([]service.PipelineView, error)
	Get(ctx context.Context, userID string, projectID string, pipelineID string) (service.PipelineView, error)
	Update(ctx context.Context, userID string, projectID string, pipelineID string, input model.Input) (service.PipelineView, error)
	Delete(ctx context.Context, userID string, projectID string, pipelineID string) error
	Start(ctx context.Context, userID string, projectID string, pipelineID string) (service.RunView, error)
	ListRuns(ctx context.Context, userID string, projectID string, pipelineID string) ([]service.RunView, error)
	GetRun(ctx context.Context, userID string, projectID string, pipelineID string, runID string) (service.RunView, error)
	Cancel(ctx context.Context, userID string, projectID string, pipelineID string, runID string) (service.RunView, error)
	Logs(ctx context.Context, userID string, projectID string, ref service.StepRef) (service.LogsView, error)
}

// PipelineController は、パイプラインの API の入口。
type PipelineController struct {
	// useCase は、手順。
	useCase PipelineUseCase
}

// NewPipelineController は、controller を作る。
func NewPipelineController(useCase PipelineUseCase) *PipelineController {
	return &PipelineController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *PipelineController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/pipelines"
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("GET "+base+"/{pipeline_id}", ctrl.get)
	route("PUT "+base+"/{pipeline_id}", ctrl.update)
	route("DELETE "+base+"/{pipeline_id}", ctrl.remove)
	route("GET "+base+"/{pipeline_id}/runs", ctrl.listRuns)
	route("POST "+base+"/{pipeline_id}/runs", ctrl.start)
	route("GET "+base+"/{pipeline_id}/runs/{run_id}", ctrl.getRun)
	route("POST "+base+"/{pipeline_id}/runs/{run_id}/cancel", ctrl.cancel)
	route("GET "+base+"/{pipeline_id}/runs/{run_id}/steps/{step}/logs", ctrl.logs)
}

// body は、定義を作る、変える要求の本文。
type body struct {
	Name           string `json:"name"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Workspace      *struct {
		SizeMB int    `json:"size_mb"`
		Path   string `json:"path"`
	} `json:"workspace"`
	Steps []stepBody `json:"steps"`
}

// stepBody は、step の本文。CPU はコアの数。省いた大きさと制限時間は既定。
type stepBody struct {
	Name           string            `json:"name"`
	SpecID         string            `json:"spec_id"`
	Command        string            `json:"command"`
	CPU            float64           `json:"cpu"`
	MemoryMB       int               `json:"memory_mb"`
	Retries        int               `json:"retries"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	Volumes        map[string]string `json:"volumes"`
}

// input は、本文を model の入力にする。
func (request body) input() model.Input {
	input := model.Input{Name: request.Name, TimeoutSeconds: request.TimeoutSeconds}
	if request.Workspace != nil {
		input.WorkspaceMB, input.WorkspacePath = request.Workspace.SizeMB, request.Workspace.Path
	}
	for _, step := range request.Steps {
		input.Steps = append(input.Steps, model.Step{Name: step.Name, SpecID: step.SpecID, Command: step.Command, CPUMillis: workloadmodel.CoresToMillis(step.CPU),
			MemoryMB: step.MemoryMB, Retries: step.Retries, TimeoutSeconds: step.TimeoutSeconds, Volumes: step.Volumes})
	}
	return input
}

// scope は、ログイン中の利用者と、URL のプロジェクトの ID を返す。
func scope(request *http.Request) (string, string, error) {
	user, userError := httpx.UserFrom(request.Context())
	return user.ID, request.PathValue("project_id"), userError
}

// create は、定義を作る(201)。
func (ctrl *PipelineController) create(writer http.ResponseWriter, request *http.Request) error {
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, createError := ctrl.useCase.Create(request.Context(), user, projectID, content.input())
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, view)
}

// list は、定義の一覧を返す。
func (ctrl *PipelineController) list(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	views, listError := ctrl.useCase.List(request.Context(), user, projectID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// get は、定義を返す。
func (ctrl *PipelineController) get(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, getError := ctrl.useCase.Get(request.Context(), user, projectID, request.PathValue("pipeline_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// update は、定義を置き換える。
func (ctrl *PipelineController) update(writer http.ResponseWriter, request *http.Request) error {
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, updateError := ctrl.useCase.Update(request.Context(), user, projectID, request.PathValue("pipeline_id"), content.input())
	if updateError != nil {
		return updateError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// remove は、定義を消す(204)。
func (ctrl *PipelineController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user, projectID, request.PathValue("pipeline_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// start は、実行する(202)。
func (ctrl *PipelineController) start(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, startError := ctrl.useCase.Start(request.Context(), user, projectID, request.PathValue("pipeline_id"))
	if startError != nil {
		return startError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// listRuns は、実行の一覧を返す。
func (ctrl *PipelineController) listRuns(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	views, listError := ctrl.useCase.ListRuns(request.Context(), user, projectID, request.PathValue("pipeline_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// getRun は、実行を返す。
func (ctrl *PipelineController) getRun(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, getError := ctrl.useCase.GetRun(request.Context(), user, projectID, request.PathValue("pipeline_id"), request.PathValue("run_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// cancel は、動いている実行を中止する。
func (ctrl *PipelineController) cancel(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, cancelError := ctrl.useCase.Cancel(request.Context(), user, projectID, request.PathValue("pipeline_id"), request.PathValue("run_id"))
	if cancelError != nil {
		return cancelError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// logs は、step のログを返す。step は 0 から数えた順番。
func (ctrl *PipelineController) logs(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	step, parseError := strconv.Atoi(request.PathValue("step"))
	if parseError != nil {
		return apperror.NotFound()
	}
	view, logsError := ctrl.useCase.Logs(request.Context(), user, projectID, service.StepRef{PipelineID: request.PathValue("pipeline_id"), RunID: request.PathValue("run_id"), Step: step})
	if logsError != nil {
		return logsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}
