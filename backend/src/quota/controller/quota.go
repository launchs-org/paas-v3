// Package controller は、上限と使用量の API を持つ。
package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/quota/model"
)

// QuotaUseCase は、controller が使う手順(service が満たす)。
type QuotaUseCase interface {
	Get(ctx context.Context, userID string) (model.Limits, model.Usage, error)
}

// QuotaController は、上限の API の入口。
type QuotaController struct {
	// useCase は、手順。
	useCase QuotaUseCase
}

// NewQuotaController は、controller を作る。
func NewQuotaController(useCase QuotaUseCase) *QuotaController {
	return &QuotaController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *QuotaController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/quota", requireUser(httpx.Wrap(ctrl.get)))
}

// get は、自分の上限と使用量を返す。
func (ctrl *QuotaController) get(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	limits, usage, getError := ctrl.useCase.Get(request.Context(), user.ID)
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"limits": limits, "usage": usage})
}
