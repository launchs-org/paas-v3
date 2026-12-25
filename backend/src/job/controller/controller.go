// Package controller は、ジョブの API の入口(ジョブの作成、変更、一時停止、今すぐの実行、実行の記録とログ)を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/job/service"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// JobUseCase は、controller が使う手順(service が満たす)。
type JobUseCase interface {
	Create(ctx context.Context, userID string, projectID string, input service.Input) (service.JobView, error)
	List(ctx context.Context, userID string, projectID string) ([]service.JobView, error)
	Get(ctx context.Context, userID string, projectID string, jobID string) (service.JobView, error)
	Update(ctx context.Context, userID string, projectID string, jobID string, input service.Input) (service.JobView, error)
	Delete(ctx context.Context, userID string, projectID string, jobID string) error
	Pause(ctx context.Context, userID string, projectID string, jobID string) (service.JobView, error)
	Resume(ctx context.Context, userID string, projectID string, jobID string) (service.JobView, error)
	RunNow(ctx context.Context, userID string, projectID string, jobID string) (service.RunView, error)
	ListRuns(ctx context.Context, userID string, projectID string, jobID string) ([]service.RunView, error)
	ListProjectRuns(ctx context.Context, userID string, projectID string) ([]service.RunView, error)
	GetRun(ctx context.Context, userID string, projectID string, jobID string, runID string) (service.RunView, error)
	Cancel(ctx context.Context, userID string, projectID string, jobID string, runID string) (service.RunView, error)
	Logs(ctx context.Context, userID string, projectID string, jobID string, runID string) (service.LogsView, error)
}

// JobController は、ジョブの API の入口。
type JobController struct {
	// useCase は、手順。
	useCase JobUseCase
}

// NewJobController は、controller を作る。
func NewJobController(useCase JobUseCase) *JobController {
	return &JobController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *JobController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}"
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET "+base+"/jobs", ctrl.list)
	route("POST "+base+"/jobs", ctrl.create)
	route("GET "+base+"/jobs/{job_id}", ctrl.get)
	route("PUT "+base+"/jobs/{job_id}", ctrl.update)
	route("DELETE "+base+"/jobs/{job_id}", ctrl.remove)
	route("POST "+base+"/jobs/{job_id}/pause", ctrl.pause)
	route("POST "+base+"/jobs/{job_id}/resume", ctrl.resume)
	route("GET "+base+"/jobs/{job_id}/runs", ctrl.listRuns)
	route("POST "+base+"/jobs/{job_id}/runs", ctrl.runNow)
	route("GET "+base+"/jobs/{job_id}/runs/{run_id}", ctrl.getRun)
	route("POST "+base+"/jobs/{job_id}/runs/{run_id}/cancel", ctrl.cancel)
	route("GET "+base+"/jobs/{job_id}/runs/{run_id}/logs", ctrl.logs)
	route("GET "+base+"/job-runs", ctrl.listProjectRuns)
}

// body は、ジョブを作る、変える要求の本文。
type body struct {
	Name    string `json:"name"`
	SpecID  string `json:"spec_id"`
	Command string `json:"command"`
	// CPU はコアの数、MemoryMB はメモリ(MB)。省くと既定。Volumes は、データの場所ごとのボリュームの名前。
	CPU      float64           `json:"cpu"`
	MemoryMB int               `json:"memory_mb"`
	Volumes  map[string]string `json:"volumes"`
	Schedule scheduleBody      `json:"schedule"`
}

// scheduleBody は、予定の本文。
type scheduleBody struct {
	Kind    string `json:"kind"`
	At      string `json:"at"`
	Minute  *int   `json:"minute"`
	Time    string `json:"time"`
	Weekday string `json:"weekday"`
	Cron    string `json:"cron"`
}

// input は、本文を service の入力にする。
func (request body) input() service.Input {
	return service.Input{Name: request.Name, SpecID: request.SpecID, Command: request.Command,
		CPUMillis: workloadmodel.CoresToMillis(request.CPU), MemoryMB: request.MemoryMB, Volumes: request.Volumes, Schedule: model.ScheduleInput{
			Kind: request.Schedule.Kind, At: request.Schedule.At, Minute: request.Schedule.Minute, Time: request.Schedule.Time, Weekday: request.Schedule.Weekday, Cron: request.Schedule.Cron}}
}

// userID は、ログイン中の利用者の ID を返す。
func userID(request *http.Request) (string, error) {
	user, userError := httpx.UserFrom(request.Context())
	return user.ID, userError
}

// scope は、利用者と、URL のプロジェクトの ID を返す。
func scope(request *http.Request) (string, string, error) {
	user, userError := userID(request)
	return user, request.PathValue("project_id"), userError
}

// create は、ジョブを作る(201)。
func (ctrl *JobController) create(writer http.ResponseWriter, request *http.Request) error {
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

// list は、ジョブの一覧を返す。
func (ctrl *JobController) list(writer http.ResponseWriter, request *http.Request) error {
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

// get は、ジョブを返す。
func (ctrl *JobController) get(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, getError := ctrl.useCase.Get(request.Context(), user, projectID, request.PathValue("job_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// update は、ジョブを置き換える。
func (ctrl *JobController) update(writer http.ResponseWriter, request *http.Request) error {
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, updateError := ctrl.useCase.Update(request.Context(), user, projectID, request.PathValue("job_id"), content.input())
	if updateError != nil {
		return updateError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// remove は、ジョブを消す(204)。
func (ctrl *JobController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user, projectID, request.PathValue("job_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// pause は、ジョブを一時停止にする。
func (ctrl *JobController) pause(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, pauseError := ctrl.useCase.Pause(request.Context(), user, projectID, request.PathValue("job_id"))
	if pauseError != nil {
		return pauseError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// resume は、一時停止を解く。
func (ctrl *JobController) resume(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, resumeError := ctrl.useCase.Resume(request.Context(), user, projectID, request.PathValue("job_id"))
	if resumeError != nil {
		return resumeError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// runNow は、ジョブを今すぐ動かす(202。動き始めた実行を返す)。
func (ctrl *JobController) runNow(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, runError := ctrl.useCase.RunNow(request.Context(), user, projectID, request.PathValue("job_id"))
	if runError != nil {
		return runError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// listRuns は、ジョブの実行の一覧を返す。
func (ctrl *JobController) listRuns(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	views, listError := ctrl.useCase.ListRuns(request.Context(), user, projectID, request.PathValue("job_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// listProjectRuns は、プロジェクト全体の実行の一覧を返す。
func (ctrl *JobController) listProjectRuns(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	views, listError := ctrl.useCase.ListProjectRuns(request.Context(), user, projectID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// getRun は、実行を返す。
func (ctrl *JobController) getRun(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, getError := ctrl.useCase.GetRun(request.Context(), user, projectID, request.PathValue("job_id"), request.PathValue("run_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// cancel は、動いている実行を止める。
func (ctrl *JobController) cancel(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, cancelError := ctrl.useCase.Cancel(request.Context(), user, projectID, request.PathValue("job_id"), request.PathValue("run_id"))
	if cancelError != nil {
		return cancelError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// logs は、実行のログを返す。
func (ctrl *JobController) logs(writer http.ResponseWriter, request *http.Request) error {
	user, projectID, scopeError := scope(request)
	if scopeError != nil {
		return scopeError
	}
	view, logsError := ctrl.useCase.Logs(request.Context(), user, projectID, request.PathValue("job_id"), request.PathValue("run_id"))
	if logsError != nil {
		return logsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}
