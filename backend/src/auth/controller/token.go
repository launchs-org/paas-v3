package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	tokenmodel "github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// TokenAuthenticator は、API トークンから、利用者とトークンを返す。
type TokenAuthenticator interface {
	Authenticate(ctx context.Context, value string, ip string) (model.User, tokenmodel.Token, error)
}

// UseTokens は、API トークンの認証を使えるようにする(組み立てのときに 1 回呼ぶ)。
func (ctrl *AuthController) UseTokens(tokens TokenAuthenticator) { ctrl.tokens = tokens }

// bearerToken は、Authorization: Bearer の値を返す。
func bearerToken(request *http.Request) (string, bool) {
	value, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	return strings.TrimSpace(value), found
}

// requireToken は、トークンを確かめ、その範囲の要求だけを通す。
func (ctrl *AuthController) requireToken(writer http.ResponseWriter, request *http.Request, value string, next http.Handler) {
	if ctrl.tokens == nil {
		httpx.WriteError(request.Context(), writer, apperror.Unauthorized())
		return
	}
	user, token, authError := ctrl.tokens.Authenticate(request.Context(), value, ctrl.clientIP.Of(request))
	if authError != nil {
		httpx.WriteError(request.Context(), writer, authError)
		return
	}
	if user.MustChangePassword {
		httpx.WriteError(request.Context(), writer, errPasswordChangeRequired())
		return
	}
	allowError := token.Allow(tokenmodel.Request{Reading: request.Method == http.MethodGet || request.Method == http.MethodHead, Path: request.URL.Path, ProjectID: request.PathValue("project_id")})
	if allowError != nil {
		// 対象ではないプロジェクトは、あることを教えないように、無いものと同じにする。
		if errors.Is(allowError, tokenmodel.ErrOtherProject) {
			httpx.WriteError(request.Context(), writer, apperror.NotFound())
			return
		}
		httpx.WriteError(request.Context(), writer, apperror.Forbidden(allowError.Error()))
		return
	}
	access := &httpx.TokenAccess{Name: token.Name, Scope: token.Scope, ProjectIDs: token.ProjectIDs}
	if token.ExpiresAt != nil {
		access.ExpiresAt = token.ExpiresAt.UTC().Format(time.RFC3339)
	}
	ctx := httpx.WithUser(request.Context(), httpx.User{ID: user.ID, Name: user.UserName, Role: user.Role, Token: access})
	next.ServeHTTP(writer, request.WithContext(ctx))
}
