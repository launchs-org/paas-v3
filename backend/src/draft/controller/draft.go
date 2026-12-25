// Package controller は、下書きの API の入口を持つ。
package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/draft/service"
)

// DraftUseCase は、controller が使う手順(service が満たす)。
type DraftUseCase interface {
	List(ctx context.Context, userID string, projectID string) ([]service.Summary, error)
	Get(ctx context.Context, userID string, projectID string, draftID string) (service.View, error)
	Create(ctx context.Context, userID string, projectID string, input service.Input) (service.Summary, error)
	Replace(ctx context.Context, userID string, projectID string, draftID string, input service.Input) error
	Delete(ctx context.Context, userID string, projectID string, draftID string) error
}

// DraftController は、下書きの API の入口。
type DraftController struct {
	// useCase は、手順。
	useCase DraftUseCase
}

// NewDraftController は、controller を作る。
func NewDraftController(useCase DraftUseCase) *DraftController {
	return &DraftController{useCase: useCase}
}

// target は、要求の利用者とパスの ID。
type target struct {
	userID    string
	projectID string
	draftID   string
}

// Register は、API を登録する。
func (ctrl *DraftController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/drafts"
	route := func(pattern string, handler func(http.ResponseWriter, *http.Request, target) error) {
		mux.Handle(pattern, requireUser(httpx.Wrap(func(writer http.ResponseWriter, request *http.Request) error {
			user, userError := httpx.UserFrom(request.Context())
			if userError != nil {
				return userError
			}
			return handler(writer, request, target{userID: user.ID, projectID: request.PathValue("project_id"), draftID: request.PathValue("draft_id")})
		})))
	}
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("GET "+base+"/{draft_id}", ctrl.get)
	route("PUT "+base+"/{draft_id}", ctrl.save)
	route("DELETE "+base+"/{draft_id}", ctrl.remove)
}

// body は、下書きの本文。
type body struct {
	Title string          `json:"title"`
	State json.RawMessage `json:"state"`
}

// list は、下書きの一覧を返す。
func (ctrl *DraftController) list(writer http.ResponseWriter, request *http.Request, at target) error {
	drafts, listError := ctrl.useCase.List(request.Context(), at.userID, at.projectID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": drafts})
}

// get は、下書きを返す。秘密の値を含むので、キャッシュさせない。
func (ctrl *DraftController) get(writer http.ResponseWriter, request *http.Request, at target) error {
	draft, getError := ctrl.useCase.Get(request.Context(), at.userID, at.projectID, at.draftID)
	if getError != nil {
		return getError
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, draft)
}

// create は、下書きを作る。
func (ctrl *DraftController) create(writer http.ResponseWriter, request *http.Request, at target) error {
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	draft, createError := ctrl.useCase.Create(request.Context(), at.userID, at.projectID, service.Input{Title: content.Title, State: content.State})
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, draft)
}

// save は、下書きを置き換える。
func (ctrl *DraftController) save(writer http.ResponseWriter, request *http.Request, at target) error {
	var content body
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	if saveError := ctrl.useCase.Replace(request.Context(), at.userID, at.projectID, at.draftID, service.Input{Title: content.Title, State: content.State}); saveError != nil {
		return saveError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// remove は、下書きを消す。
func (ctrl *DraftController) remove(writer http.ResponseWriter, request *http.Request, at target) error {
	if deleteError := ctrl.useCase.Delete(request.Context(), at.userID, at.projectID, at.draftID); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}
