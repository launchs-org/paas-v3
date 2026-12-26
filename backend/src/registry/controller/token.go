// Package controller は、レジストリの token の口を持つ。ノード(containerd)が、image_pull_auth のユーザー名とパスワードを JWT に替えに来る。
package controller

import (
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/registry/model"
)

// tokenLifetime は、pull の token の期限。
const tokenLifetime = 5 * time.Minute

// TokenController は、token の口。
type TokenController struct {
	// registry は、認証と署名。nil なら、この機能は無い。
	registry *model.Registry
}

// NewTokenController は、controller を作る。
func NewTokenController(registry *model.Registry) *TokenController {
	return &TokenController{registry: registry}
}

// Register は、API を登録する(利用者のセッションは使わない。認証は Basic)。
func (ctrl *TokenController) Register(mux *http.ServeMux, _ func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/registry/token", httpx.Wrap(ctrl.token))
}

// token は、自分のプロジェクトの下の pull だけを許す token を返す。
func (ctrl *TokenController) token(writer http.ResponseWriter, request *http.Request) error {
	if ctrl.registry == nil {
		return apperror.NotFound()
	}
	username, password, found := request.BasicAuth()
	if !found {
		return apperror.Unauthorized()
	}
	projectID, ok := ctrl.registry.Authenticate(username, password)
	if !ok {
		return apperror.Unauthorized()
	}
	token, tokenError := ctrl.registry.Token(username, model.PullAccess(projectID, request.URL.Query()["scope"]), tokenLifetime)
	if tokenError != nil {
		return apperror.Internal(tokenError)
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, map[string]any{"token": token, "access_token": token, "expires_in": int(tokenLifetime.Seconds())})
}
