package controller

import (
	"context"
	"net/http"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// HookUseCase は、controller が使う手順(service が満たす)。
type HookUseCase interface {
	Notify(ctx context.Context, token string) error
}

// HookController は、workflow からの知らせを受ける入口。認証は、Authorization の GitHub Actions の OIDC token だけ(セッションも Origin も要らない)。
type HookController struct {
	// useCase は、手順。
	useCase HookUseCase
}

// NewHookController は、controller を作る。
func NewHookController(useCase HookUseCase) *HookController {
	return &HookController{useCase: useCase}
}

// Register は、API を登録する(利用者のセッションを求めない)。
func (ctrl *HookController) Register(mux *http.ServeMux, _ func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/github/hooks/build", httpx.Wrap(ctrl.build))
}

// build は、ビルドの終わりの知らせを受け付ける。本文は読まない。受け付けたら 202(結び付けの有無は、返さない)。token が認められなければ 401。
func (ctrl *HookController) build(writer http.ResponseWriter, request *http.Request) error {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	if !found || token == "" {
		return apperror.Unauthorized()
	}
	if notifyError := ctrl.useCase.Notify(request.Context(), token); notifyError != nil {
		return notifyError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
