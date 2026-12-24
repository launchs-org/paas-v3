// Package controller は、テンプレートの API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/template/model"
	"github.com/launchs-org/paas-v3/src/template/service"
)

// TemplateUseCase は、controller が使う手順(service が満たす)。
type TemplateUseCase interface {
	Catalog(ctx context.Context) []service.Item
	Detail(ctx context.Context, id string) (service.Detail, error)
	Apply(ctx context.Context, userID string, projectID string, input service.ApplyInput) (service.ApplyView, error)
	Progress(ctx context.Context, userID string, projectID string, applyID string) (service.ApplyView, error)
	List(ctx context.Context, userID string, projectID string) ([]service.ApplyView, error)
	Values(ctx context.Context, userID string, projectID string, applyID string) (map[string]string, string, error)
}

// TemplateController は、テンプレートの API の入口。
type TemplateController struct {
	// useCase は、手順。
	useCase TemplateUseCase
}

// NewTemplateController は、controller を作る。
func NewTemplateController(useCase TemplateUseCase) *TemplateController {
	return &TemplateController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *TemplateController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET /api/v1/templates", ctrl.catalog)
	route("GET /api/v1/templates/{template_id}", ctrl.detail)
	base := "/api/v1/projects/{project_id}/template-applies"
	route("POST "+base, ctrl.apply)
	route("GET "+base, ctrl.list)
	route("GET "+base+"/{apply_id}", ctrl.progress)
	route("GET "+base+"/{apply_id}/values", ctrl.values)
}

// catalog は、テンプレートの一覧を返す。
func (ctrl *TemplateController) catalog(writer http.ResponseWriter, request *http.Request) error {
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": ctrl.useCase.Catalog(request.Context())})
}

// detail は、テンプレートの詳細を返す。
func (ctrl *TemplateController) detail(writer http.ResponseWriter, request *http.Request) error {
	detail, detailError := ctrl.useCase.Detail(request.Context(), request.PathValue("template_id"))
	if detailError != nil {
		return detailError
	}
	return httpx.WriteJSON(writer, http.StatusOK, detail)
}

// apply は、テンプレートを適用する(202。進み具合は、返った id で読む)。
func (ctrl *TemplateController) apply(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		TemplateID string            `json:"template_id"`
		Name       string            `json:"name"`
		Values     map[string]string `json:"values"`
		Overrides  model.Overrides   `json:"overrides"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	view, applyError := ctrl.useCase.Apply(request.Context(), user.ID, request.PathValue("project_id"), service.ApplyInput{TemplateID: body.TemplateID, Name: body.Name, Values: body.Values, Overrides: body.Overrides})
	if applyError != nil {
		return applyError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// list は、適用の記録を返す。
func (ctrl *TemplateController) list(writer http.ResponseWriter, request *http.Request) error {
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

// progress は、適用の進み具合を返す。
func (ctrl *TemplateController) progress(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	view, progressError := ctrl.useCase.Progress(request.Context(), user.ID, request.PathValue("project_id"), request.PathValue("apply_id"))
	if progressError != nil {
		return progressError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// values は、適用で使った値(自動で作ったパスワードを含む)と、展開した案内を返す。キャッシュさせない。
func (ctrl *TemplateController) values(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	values, notes, valuesError := ctrl.useCase.Values(request.Context(), user.ID, request.PathValue("project_id"), request.PathValue("apply_id"))
	if valuesError != nil {
		return valuesError
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, map[string]any{"values": values, "notes": notes})
}
