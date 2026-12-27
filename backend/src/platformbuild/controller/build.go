// Package controller は、基盤でのビルドの登録の API を持つ。
package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/platformbuild/model"
	"github.com/launchs-org/paas-v3/src/platformbuild/service"
	registryservice "github.com/launchs-org/paas-v3/src/registry/service"
)

// BuildUseCase は、controller が使う手順(service が満たす)。
type BuildUseCase interface {
	Available() bool
	Create(ctx context.Context, userID string, projectID string, input model.Input) (service.Created, error)
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Delete(ctx context.Context, userID string, projectID string, buildID string) error
	Usage(ctx context.Context, userID string, projectID string) (registryservice.Usage, error)
	Rebuild(ctx context.Context, userID string, projectID string, target service.RebuildTarget) error
}

// BuildController は、ビルドの登録の API の入口。
type BuildController struct {
	// useCase は、手順。
	useCase BuildUseCase
}

// NewBuildController は、controller を作る。
func NewBuildController(useCase BuildUseCase) *BuildController {
	return &BuildController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *BuildController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	base := "/api/v1/projects/{project_id}/builds"
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("DELETE "+base+"/{build_id}", ctrl.remove)
	route("GET /api/v1/projects/{project_id}/image-usage", ctrl.usage)
	route("POST /api/v1/projects/{project_id}/specs/{spec_id}/versions/{version}/rebuild", ctrl.rebuild)
}

// body は、登録の本文。
type body struct {
	Name       string       `json:"name"`
	URL        string       `json:"url"`
	Branch     string       `json:"branch"`
	Context    string       `json:"context"`
	Method     string       `json:"method"`
	Dockerfile string       `json:"dockerfile"`
	Ports      []model.Port `json:"ports"`
	Publish    bool         `json:"publish"`
	Alias      string       `json:"alias"`
}

// list は、登録の一覧と、この機能が使えるかを返す。
func (ctrl *BuildController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	builds, listError := ctrl.useCase.List(request.Context(), user.ID, request.PathValue("project_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"available": ctrl.useCase.Available(), "items": builds})
}

// create は、登録して、すぐ 1 回ビルドする(201)。
func (ctrl *BuildController) create(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	input := model.Input{Name: content.Name, URL: content.URL, Branch: content.Branch, Context: content.Context, Method: content.Method, Dockerfile: content.Dockerfile,
		Ports: content.Ports, Publish: content.Publish, Alias: content.Alias}
	created, createError := ctrl.useCase.Create(request.Context(), user.ID, request.PathValue("project_id"), input)
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, created)
}

// remove は、登録を解除する(204)。
func (ctrl *BuildController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user.ID, request.PathValue("project_id"), request.PathValue("build_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// usage は、プロジェクトのイメージの使用量を返す。
func (ctrl *BuildController) usage(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	usage, usageError := ctrl.useCase.Usage(request.Context(), user.ID, request.PathValue("project_id"))
	if usageError != nil {
		return usageError
	}
	return httpx.WriteJSON(writer, http.StatusOK, usage)
}

// rebuild は、版のイメージをもう一度ビルドする(202)。
func (ctrl *BuildController) rebuild(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	version, parseError := strconv.Atoi(request.PathValue("version"))
	if parseError != nil || version < 1 {
		return apperror.InvalidRequest("版の番号は 1 以上にしてください")
	}
	target := service.RebuildTarget{SpecID: request.PathValue("spec_id"), Version: version}
	if rebuildError := ctrl.useCase.Rebuild(request.Context(), user.ID, request.PathValue("project_id"), target); rebuildError != nil {
		return rebuildError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
