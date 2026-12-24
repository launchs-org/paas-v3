// Package controller は、サービス(ポート)の API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/portsvc/service"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// PortUseCase は、controller が使う手順(service が満たす)。
type PortUseCase interface {
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Add(ctx context.Context, userID string, projectID string, workloadID string, port runtime.Port) error
	Remove(ctx context.Context, userID string, projectID string, workloadID string, name string) error
}

// PortController は、サービスの API の入口。
type PortController struct {
	// useCase は、手順。
	useCase PortUseCase
}

// NewPortController は、controller を作る。
func NewPortController(useCase PortUseCase) *PortController {
	return &PortController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *PortController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/services"
	mux.Handle("GET "+base, requireUser(httpx.Wrap(ctrl.list)))
	mux.Handle("POST "+base, requireUser(httpx.Wrap(ctrl.add)))
	mux.Handle("DELETE "+base+"/{workload_id}/{name}", requireUser(httpx.Wrap(ctrl.remove)))
}

// list は、サービスの一覧を返す。
func (ctrl *PortController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	views, listError := ctrl.useCase.List(request.Context(), user.ID, request.PathValue("project_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// add は、サービスを足す(202)。
func (ctrl *PortController) add(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		WorkloadID string `json:"workload_id"`
		Name       string `json:"name"`
		Port       int    `json:"port"`
		Protocol   string `json:"protocol"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	port := runtime.Port{Name: body.Name, Port: body.Port, Protocol: body.Protocol}
	if addError := ctrl.useCase.Add(request.Context(), user.ID, request.PathValue("project_id"), body.WorkloadID, port); addError != nil {
		return addError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// remove は、サービスを消す(202)。
func (ctrl *PortController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	err := ctrl.useCase.Remove(request.Context(), user.ID, request.PathValue("project_id"), request.PathValue("workload_id"), request.PathValue("name"))
	if err != nil {
		return err
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
