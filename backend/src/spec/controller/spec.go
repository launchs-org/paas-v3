// Package controller は、spec の API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/service"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// SpecUseCase は、controller が使う手順(service が満たす)。
type SpecUseCase interface {
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Get(ctx context.Context, userID string, projectID string, specID string) (service.View, error)
	Values(ctx context.Context, userID string, projectID string, specID string) (runtime.SpecInput, error)
	Create(ctx context.Context, userID string, projectID string, name string, content runtime.SpecInput) (service.View, error)
	Update(ctx context.Context, userID string, projectID string, specID string, change func(*runtime.SpecInput) error) (service.UpdateResult, error)
	Delete(ctx context.Context, userID string, projectID string, specID string) error
	Launch(ctx context.Context, userID string, projectID string, specID string, input service.LaunchInput) (workloadservice.View, error)
	Apply(ctx context.Context, userID string, projectID string, specID string, input service.ApplyInput) (workloadservice.View, error)
	Versions(ctx context.Context, userID string, projectID string, specID string) ([]service.VersionView, error)
	Restore(ctx context.Context, userID string, projectID string, specID string, version int) (service.UpdateResult, error)
	OfWorkloadView(ctx context.Context, userID string, projectID string, workloadID string) (service.WorkloadSpec, error)
	SetAutoUpdate(ctx context.Context, userID string, projectID string, workloadID string, enabled bool) error
}

// SpecController は、spec の API の入口。
type SpecController struct {
	// useCase は、手順。
	useCase SpecUseCase
}

// NewSpecController は、controller を作る。
func NewSpecController(useCase SpecUseCase) *SpecController {
	return &SpecController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *SpecController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/specs"
	route := func(pattern string, handler func(http.ResponseWriter, *http.Request, target) error) {
		mux.Handle(pattern, requireUser(httpx.Wrap(func(writer http.ResponseWriter, request *http.Request) error {
			user, userError := httpx.UserFrom(request.Context())
			if userError != nil {
				return userError
			}
			return handler(writer, request, target{userID: user.ID, projectID: request.PathValue("project_id"), specID: request.PathValue("spec_id"), workloadID: request.PathValue("workload_id"), version: request.PathValue("version")})
		})))
	}
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("GET "+base+"/{spec_id}", ctrl.get)
	route("PATCH "+base+"/{spec_id}", ctrl.update)
	route("DELETE "+base+"/{spec_id}", ctrl.remove)
	route("GET "+base+"/{spec_id}/values", ctrl.values)
	route("POST "+base+"/{spec_id}/launch", ctrl.launch)
	route("POST "+base+"/{spec_id}/apply", ctrl.apply)
	route("GET "+base+"/{spec_id}/versions", ctrl.versions)
	route("POST "+base+"/{spec_id}/versions/{version}/restore", ctrl.restore)
	workload := "/api/v1/projects/{project_id}/workloads/{workload_id}/spec"
	route("GET "+workload, ctrl.ofWorkload)
	route("PUT "+workload+"/auto-update", ctrl.autoUpdate)
}

// target は、要求の利用者とパスの ID。
type target struct {
	userID    string
	projectID string
	specID    string
	// workloadID と version は、そのパスがある操作だけ。
	workloadID string
	version    string
}

// list は、spec の一覧を返す。
func (ctrl *SpecController) list(writer http.ResponseWriter, request *http.Request, at target) error {
	specs, listError := ctrl.useCase.List(request.Context(), at.userID, at.projectID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": specs})
}

// get は、spec を 1 つ返す。
func (ctrl *SpecController) get(writer http.ResponseWriter, request *http.Request, at target) error {
	spec, getError := ctrl.useCase.Get(request.Context(), at.userID, at.projectID, at.specID)
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, spec)
}

// values は、spec の中身を、秘密の値も含めて返すので、キャッシュさせない。
func (ctrl *SpecController) values(writer http.ResponseWriter, request *http.Request, at target) error {
	content, valuesError := ctrl.useCase.Values(request.Context(), at.userID, at.projectID, at.specID)
	if valuesError != nil {
		return valuesError
	}
	// ワークロードの値の応答と同じ形にする(他の項目は、spec の応答にある)。
	return httpx.WriteSecretJSON(writer, http.StatusOK, map[string]any{"env": append([]runtime.EnvVarInput{}, content.Env...), "files": append([]runtime.FileInput{}, content.Files...)})
}

// createBody は、spec を作る本文。
type createBody struct {
	Name    string                `json:"name"`
	Image   string                `json:"image"`
	Command []string              `json:"command"`
	Args    []string              `json:"args"`
	Env     []runtime.EnvVarInput `json:"env"`
	Files   []runtime.FileInput   `json:"files"`
	Ports   []runtime.Port        `json:"ports"`
	// DataPaths は、ボリュームをつなぐ場所。
	DataPaths []string `json:"data_paths"`
}

// create は、spec を作る。
func (ctrl *SpecController) create(writer http.ResponseWriter, request *http.Request, at target) error {
	var body createBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	content := runtime.SpecInput{Image: body.Image, Command: body.Command, Args: body.Args, Env: body.Env, Files: body.Files, Ports: body.Ports}
	for _, path := range body.DataPaths {
		content.Mounts = append(content.Mounts, runtime.Mount{Path: path})
	}
	spec, createError := ctrl.useCase.Create(request.Context(), at.userID, at.projectID, body.Name, content)
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, spec)
}

// update は、送った項目だけを変えた新しい版を作る。
func (ctrl *SpecController) update(writer http.ResponseWriter, request *http.Request, at target) error {
	var change workloadmodel.SpecChange
	if decodeError := httpx.DecodeJSON(request, &change); decodeError != nil {
		return decodeError
	}
	result, updateError := ctrl.useCase.Update(request.Context(), at.userID, at.projectID, at.specID, change.Apply)
	if updateError != nil {
		return updateError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, result)
}

// remove は、spec を消す。
func (ctrl *SpecController) remove(writer http.ResponseWriter, request *http.Request, at target) error {
	if deleteError := ctrl.useCase.Delete(request.Context(), at.userID, at.projectID, at.specID); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// launch は、spec をワークロードとして起動する。
func (ctrl *SpecController) launch(writer http.ResponseWriter, request *http.Request, at target) error {
	var body struct {
		Name     string            `json:"name"`
		CPU      float64           `json:"cpu"`
		MemoryMB int               `json:"memory_mb"`
		Count    int               `json:"count"`
		Volumes  map[string]string `json:"volumes"`
		Ports    *[]runtime.Port   `json:"ports"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	input := service.LaunchInput{Name: body.Name, CPUMillis: workloadmodel.CoresToMillis(body.CPU), MemoryMB: body.MemoryMB, Count: body.Count, Volumes: body.Volumes, Ports: body.Ports}
	view, launchError := ctrl.useCase.Launch(request.Context(), at.userID, at.projectID, at.specID, input)
	if launchError != nil {
		return launchError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// apply は、今あるワークロードを、この spec にする。
func (ctrl *SpecController) apply(writer http.ResponseWriter, request *http.Request, at target) error {
	var body struct {
		WorkloadID string `json:"workload_id"`
		Version    int    `json:"version"`
		Reset      bool   `json:"reset"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	view, applyError := ctrl.useCase.Apply(request.Context(), at.userID, at.projectID, at.specID, service.ApplyInput{WorkloadID: body.WorkloadID, Version: body.Version, Reset: body.Reset})
	if applyError != nil {
		return applyError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}
