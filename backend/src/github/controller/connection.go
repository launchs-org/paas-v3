// Package controller は、GitHub 連携の API の入口を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/github/model"
	"github.com/launchs-org/paas-v3/src/github/service"
)

// ConnectionUseCase は、controller が使う手順(service が満たす)。
type ConnectionUseCase interface {
	Status(ctx context.Context, userID string) (service.Status, error)
	Authorize(ctx context.Context, userID string, sessionToken string) (string, error)
	Callback(ctx context.Context, userID string, sessionToken string, code string, state string) error
	Disconnect(ctx context.Context, userID string) error
	Repositories(ctx context.Context, userID string) ([]model.Repository, error)
	Source(ctx context.Context, userID string, fullName string, branch string) (service.SourceView, error)
}

// ConnectionController は、GitHub の接続と、リポジトリの読み取りの API の入口。
type ConnectionController struct {
	// useCase は、手順。sessionCookie は、セッションの Cookie の名前(state を、始めたセッションに結び付けるため)。publicOrigin は、画面の origin(戻り先)。
	useCase       ConnectionUseCase
	sessionCookie string
	publicOrigin  string
}

// NewConnectionController は、controller を作る。
func NewConnectionController(useCase ConnectionUseCase, sessionCookie string, publicOrigin string) *ConnectionController {
	return &ConnectionController{useCase: useCase, sessionCookie: sessionCookie, publicOrigin: publicOrigin}
}

// Register は、API を登録する。
func (ctrl *ConnectionController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET /api/v1/github/connection", ctrl.status)
	route("DELETE /api/v1/github/connection", ctrl.disconnect)
	route("POST /api/v1/github/connection/authorize", ctrl.authorize)
	route("GET /api/v1/github/callback", ctrl.callback)
	route("GET /api/v1/github/repositories", ctrl.repositories)
	route("GET /api/v1/github/repositories/source", ctrl.source)
}

// userOf は、要求の利用者の ID を返す。
func userOf(request *http.Request) (string, error) {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return "", userError
	}
	return user.ID, nil
}

// sessionOf は、要求のセッションの値(Cookie)を返す。
func (ctrl *ConnectionController) sessionOf(request *http.Request) (string, error) {
	cookie, cookieError := request.Cookie(ctrl.sessionCookie)
	if cookieError != nil {
		return "", apperror.Unauthorized()
	}
	return cookie.Value, nil
}

// status は、接続の状態を返す。設定が無いときも 200 で、available が false になる。
func (ctrl *ConnectionController) status(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	status, statusError := ctrl.useCase.Status(request.Context(), userID)
	if statusError != nil {
		return statusError
	}
	return httpx.WriteJSON(writer, http.StatusOK, status)
}

// authorize は、GitHub の許可の画面の URL を返す(画面は、その URL へ移動する)。
func (ctrl *ConnectionController) authorize(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	session, sessionError := ctrl.sessionOf(request)
	if sessionError != nil {
		return sessionError
	}
	authorizeURL, authorizeError := ctrl.useCase.Authorize(request.Context(), userID, session)
	if authorizeError != nil {
		return authorizeError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]string{"authorize_url": authorizeURL})
}

// callback は、GitHub から戻ってきたときの入口。成功も失敗も、画面へ戻す(失敗の理由は、URL に載せない)。
func (ctrl *ConnectionController) callback(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	session, sessionError := ctrl.sessionOf(request)
	if sessionError != nil {
		return sessionError
	}
	query := request.URL.Query()
	if query.Get("error") != "" {
		http.Redirect(writer, request, ctrl.publicOrigin+"/?github=denied", http.StatusFound)
		return nil
	}
	if callbackError := ctrl.useCase.Callback(request.Context(), userID, session, query.Get("code"), query.Get("state")); callbackError != nil {
		http.Redirect(writer, request, ctrl.publicOrigin+"/?github=error", http.StatusFound)
		return nil //nolint:nilerr // 失敗は、画面への移動(?github=error)で伝える。エラーの応答にはしない
	}
	http.Redirect(writer, request, ctrl.publicOrigin+"/?github=connected", http.StatusFound)
	return nil
}

// disconnect は、接続を解除する。
func (ctrl *ConnectionController) disconnect(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	if disconnectError := ctrl.useCase.Disconnect(request.Context(), userID); disconnectError != nil {
		return disconnectError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// repositories は、書き込める公開リポジトリの一覧を返す。
func (ctrl *ConnectionController) repositories(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	repositories, listError := ctrl.useCase.Repositories(request.Context(), userID)
	if listError != nil {
		return listError
	}
	if repositories == nil {
		repositories = []model.Repository{}
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": repositories})
}

// source は、リポジトリの構成(フォルダー、Dockerfile、ポートの推測、ブランチ)を返す。
func (ctrl *ConnectionController) source(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	query := request.URL.Query()
	view, sourceError := ctrl.useCase.Source(request.Context(), userID, query.Get("repository"), query.Get("branch"))
	if sourceError != nil {
		return sourceError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}
