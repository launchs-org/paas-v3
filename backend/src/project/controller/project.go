// Package controller は、プロジェクトの API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/project/model"
)

// ProjectUseCase は、controller が使う手順(service が満たす)。
type ProjectUseCase interface {
	Create(ctx context.Context, userID string, name string) (model.Project, error)
	Get(ctx context.Context, userID string, projectID string) (model.Project, error)
	List(ctx context.Context, userID string) ([]model.Project, error)
	Rename(ctx context.Context, userID string, projectID string, name string) (model.Project, error)
	Delete(ctx context.Context, userID string, projectID string) error
}

// ProjectController は、プロジェクトの API の入口。
type ProjectController struct {
	// useCase は、手順。
	useCase ProjectUseCase
}

// NewProjectController は、controller を作る。
func NewProjectController(useCase ProjectUseCase) *ProjectController {
	return &ProjectController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *ProjectController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/projects", requireUser(httpx.Wrap(ctrl.list)))
	mux.Handle("POST /api/v1/projects", requireUser(httpx.Wrap(ctrl.create)))
	mux.Handle("GET /api/v1/projects/{project_id}", requireUser(httpx.Wrap(ctrl.get)))
	mux.Handle("PATCH /api/v1/projects/{project_id}", requireUser(httpx.Wrap(ctrl.rename)))
	mux.Handle("DELETE /api/v1/projects/{project_id}", requireUser(httpx.Wrap(ctrl.remove)))
}

// projectBody は、プロジェクトの応答。
type projectBody struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// toBody は、プロジェクトを応答の形にする。Tenant の ID は、利用者に見せない。
func toBody(project model.Project) projectBody {
	return projectBody{ID: project.ID, Name: project.Name, Status: project.Status, CreatedAt: project.CreatedAt}
}

// list は、自分のプロジェクトの一覧を返す。
func (ctrl *ProjectController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	projects, listError := ctrl.useCase.List(request.Context(), user.ID)
	if listError != nil {
		return listError
	}
	items := make([]projectBody, 0, len(projects))
	for _, project := range projects {
		if !user.Sees(project.ID) {
			continue
		}
		items = append(items, toBody(project))
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": items})
}

// create は、プロジェクトを作る(202)。
func (ctrl *ProjectController) create(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Name string `json:"name"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	project, createError := ctrl.useCase.Create(request.Context(), user.ID, body.Name)
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, toBody(project))
}

// get は、プロジェクトを 1 つ返す。
func (ctrl *ProjectController) get(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	project, getError := ctrl.useCase.Get(request.Context(), user.ID, request.PathValue("project_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, toBody(project))
}

// rename は、プロジェクトの名前を変える。
func (ctrl *ProjectController) rename(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Name string `json:"name"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	project, renameError := ctrl.useCase.Rename(request.Context(), user.ID, request.PathValue("project_id"), body.Name)
	if renameError != nil {
		return renameError
	}
	return httpx.WriteJSON(writer, http.StatusOK, toBody(project))
}

// remove は、プロジェクトの削除を始める(202)。
func (ctrl *ProjectController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user.ID, request.PathValue("project_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
