// Package controller は、ボリュームの API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/volume/service"
)

// VolumeUseCase は、controller が使う手順(service が満たす)。
type VolumeUseCase interface {
	Create(ctx context.Context, userID string, projectID string, input service.CreateInput) (service.View, error)
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Resize(ctx context.Context, userID string, projectID string, volumeID string, sizeMB int) (service.View, error)
	Delete(ctx context.Context, userID string, projectID string, volumeID string) error
	Mount(ctx context.Context, userID string, projectID string, workloadID string, mount runtime.Mount) error
	Unmount(ctx context.Context, userID string, projectID string, workloadID string, volumeName string) error
}

// VolumeController は、ボリュームの API の入口。
type VolumeController struct {
	// useCase は、手順。
	useCase VolumeUseCase
}

// NewVolumeController は、controller を作る。
func NewVolumeController(useCase VolumeUseCase) *VolumeController {
	return &VolumeController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *VolumeController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}"
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET "+base+"/volumes", ctrl.list)
	route("POST "+base+"/volumes", ctrl.create)
	route("PATCH "+base+"/volumes/{volume_id}", ctrl.resize)
	route("DELETE "+base+"/volumes/{volume_id}", ctrl.remove)
	route("PUT "+base+"/workloads/{workload_id}/mounts/{volume_name}", ctrl.mount)
	route("DELETE "+base+"/workloads/{workload_id}/mounts/{volume_name}", ctrl.unmount)
}

// userID は、ログイン中の利用者の ID を返す。
func userID(request *http.Request) (string, error) {
	user, userError := httpx.UserFrom(request.Context())
	return user.ID, userError
}

// create は、ボリュームを作る(202)。
func (ctrl *VolumeController) create(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Name   string `json:"name"`
		SizeMB int    `json:"size_mb"`
		Shared bool   `json:"shared"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, createError := ctrl.useCase.Create(request.Context(), user, request.PathValue("project_id"), service.CreateInput{Name: body.Name, SizeMB: body.SizeMB, Shared: body.Shared})
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// list は、ボリュームの一覧を返す。
func (ctrl *VolumeController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	views, listError := ctrl.useCase.List(request.Context(), user, request.PathValue("project_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// resize は、容量を増やす(202)。
func (ctrl *VolumeController) resize(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		SizeMB int `json:"size_mb"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, resizeError := ctrl.useCase.Resize(request.Context(), user, request.PathValue("project_id"), request.PathValue("volume_id"), body.SizeMB)
	if resizeError != nil {
		return resizeError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// remove は、ボリュームを消す(202)。
func (ctrl *VolumeController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user, request.PathValue("project_id"), request.PathValue("volume_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// mount は、ボリュームをワークロードにつなぐ(202)。
func (ctrl *VolumeController) mount(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Path     string `json:"path"`
		ReadOnly bool   `json:"read_only"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	mount := runtime.Mount{Volume: request.PathValue("volume_name"), Path: body.Path, ReadOnly: body.ReadOnly}
	if mountError := ctrl.useCase.Mount(request.Context(), user, request.PathValue("project_id"), request.PathValue("workload_id"), mount); mountError != nil {
		return mountError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// unmount は、ボリュームをワークロードから外す(202)。
func (ctrl *VolumeController) unmount(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	err := ctrl.useCase.Unmount(request.Context(), user, request.PathValue("project_id"), request.PathValue("workload_id"), request.PathValue("volume_name"))
	if err != nil {
		return err
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
