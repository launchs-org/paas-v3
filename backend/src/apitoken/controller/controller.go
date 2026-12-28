// Package controller は、API トークンと CLI の認可の HTTP の入口を持つ。
package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/apitoken/service"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// UseCase は、controller が使う手順。
type UseCase interface {
	Issue(ctx context.Context, userID string, name string, grant model.Grant) (service.Issued, error)
	List(ctx context.Context, userID string) ([]model.Token, error)
	Revoke(ctx context.Context, userID string, tokenID string) error
	Start(ctx context.Context, clientName string, ip string) (service.Started, error)
	Pending(ctx context.Context, userCode string) (model.Authorization, error)
	Approve(ctx context.Context, userID string, userCode string, grant model.Grant) error
	Deny(ctx context.Context, userID string, userCode string) error
	Exchange(ctx context.Context, deviceCode string) (service.Issued, error)
}

// TokenController は、API トークンと CLI の認可の入口。
type TokenController struct {
	// useCase は、手順。
	useCase UseCase
	// clientIP は、接続元の IP を取り出す。
	clientIP func(request *http.Request) string
}

// NewTokenController は、controller を作る。
func NewTokenController(useCase UseCase, clientIP func(request *http.Request) string) *TokenController {
	return &TokenController{useCase: useCase, clientIP: clientIP}
}

// Register は、API を登録する。認可の開始と受け取りは、ログインの前の CLI が呼ぶので、認証が無い。
// 発行、一覧、失効、許可は、トークンでは呼べない(model の Allow が断る)。
func (ctrl *TokenController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) { mux.Handle(pattern, requireUser(httpx.Wrap(handler))) }
	route("GET /api/v1/api-tokens", ctrl.list)
	route("POST /api/v1/api-tokens", ctrl.issue)
	route("DELETE /api/v1/api-tokens/{token_id}", ctrl.revoke)
	mux.Handle("POST /api/v1/cli/authorizations", httpx.Wrap(ctrl.start))
	mux.Handle("POST /api/v1/cli/authorizations/token", httpx.Wrap(ctrl.exchange))
	route("GET /api/v1/cli/authorizations/{user_code}", ctrl.pending)
	route("POST /api/v1/cli/authorizations/{user_code}/approve", ctrl.approve)
	route("POST /api/v1/cli/authorizations/{user_code}/deny", ctrl.deny)
}

// tokenBody は、トークンの応答。値は、発行のときだけ入る。
type tokenBody struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scope      string     `json:"scope"`
	ProjectIDs []string   `json:"project_ids"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	Token      string     `json:"token,omitempty"`
}

// toBody は、トークンを応答の形にする。ハッシュは出さない。
func toBody(token model.Token, value string) tokenBody {
	return tokenBody{ID: token.ID, Name: token.Name, Prefix: token.Prefix, Scope: token.Scope, ProjectIDs: append([]string{}, token.ProjectIDs...),
		ExpiresAt: token.ExpiresAt, LastUsedAt: token.LastUsedAt, CreatedAt: token.CreatedAt, Token: value}
}

// grantBody は、権限の指定。expires_in_days は、省くと 90 日、0 は無期限。
type grantBody struct {
	Scope         string   `json:"scope"`
	ProjectIDs    []string `json:"project_ids"`
	ExpiresInDays *int     `json:"expires_in_days"`
}

// grant は、本文を権限の指定にする。
func (body grantBody) grant() model.Grant {
	days := model.DefaultDays
	if body.ExpiresInDays != nil {
		days = *body.ExpiresInDays
	}
	return model.Grant{Scope: body.Scope, ProjectIDs: body.ProjectIDs, Days: days}
}

// list は、本人のトークンを返す。
func (ctrl *TokenController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	tokens, listError := ctrl.useCase.List(request.Context(), user.ID)
	if listError != nil {
		return listError
	}
	items := make([]tokenBody, 0, len(tokens))
	for _, token := range tokens {
		items = append(items, toBody(token, ""))
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": items})
}

// issue は、トークンを発行する。
func (ctrl *TokenController) issue(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Name string `json:"name"`
		grantBody
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	issued, issueError := ctrl.useCase.Issue(request.Context(), user.ID, body.Name, body.grant())
	if issueError != nil {
		return issueError
	}
	return httpx.WriteSecretJSON(writer, http.StatusCreated, toBody(issued.Token, issued.Value))
}

// revoke は、トークンを失効させる。
func (ctrl *TokenController) revoke(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	if revokeError := ctrl.useCase.Revoke(request.Context(), user.ID, request.PathValue("token_id")); revokeError != nil {
		return revokeError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}
