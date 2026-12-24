// Package controller は、管理者の API(/api/v1/admin/...)の入口を持つ。管理者だけが使え、それ以外は 403。
package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/service"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// AdminUseCase は、controller が使う手順(service が満たす)。
type AdminUseCase interface {
	Overview(ctx context.Context) (service.OverviewView, error)
	ListUsers(ctx context.Context, query string, limit int, cursor string) (service.Page[service.UserView], error)
	GetUser(ctx context.Context, userID string) (service.UserView, error)
	Ban(ctx context.Context, actor service.Actor, userID string) (service.UserView, error)
	Unban(ctx context.Context, actor service.Actor, userID string) (service.UserView, error)
	Unlock(ctx context.Context, actor service.Actor, userID string) (service.UserView, error)
	SetRole(ctx context.Context, actor service.Actor, userID string, role string) (service.UserView, error)
	ResetPassword(ctx context.Context, actor service.Actor, userID string) (service.TemporaryPassword, error)
	GetUserQuota(ctx context.Context, userID string) (service.QuotaView, error)
	SetUserQuota(ctx context.Context, actor service.Actor, userID string, overrides model.QuotaOverrides) (service.QuotaView, error)
	GetDefaults(ctx context.Context) (model.QuotaOverrides, error)
	SetDefaults(ctx context.Context, actor service.Actor, defaults model.QuotaOverrides) (model.QuotaOverrides, error)
	CreateInvitation(ctx context.Context, actor service.Actor, expiresInHours int, note string) (service.NewInvitation, error)
	ListInvitations(ctx context.Context, limit int, cursor string) (service.Page[service.InvitationView], error)
	RevokeInvitation(ctx context.Context, actor service.Actor, invitationID string) error
	ListLoginEvents(ctx context.Context, result string, userName string, limit int, cursor string) (service.Page[service.LoginEventView], error)
	ListWorkloads(ctx context.Context, query string, userID string, limit int, cursor string) (service.Page[service.WorkloadView], error)
	ListSuspicious(ctx context.Context, hours int, minFailures int) ([]service.SuspiciousView, error)
	ListBlocks(ctx context.Context) ([]service.BlockView, error)
	AddBlock(ctx context.Context, actor service.Actor, network string, reason string, expiresInHours int) (service.BlockView, error)
	RemoveBlock(ctx context.Context, actor service.Actor, blockID string) error
	ListAudit(ctx context.Context, action string, limit int, cursor string) (service.Page[service.AuditView], error)
}

// ClientIPOf は、要求の接続元の IP を返す(auth の ClientIP が満たす)。
type ClientIPOf interface {
	Of(request *http.Request) string
}

// AdminController は、管理者の API の入口。
type AdminController struct {
	// useCase は、手順。clientIP は、接続元の取り出し。
	useCase  AdminUseCase
	clientIP ClientIPOf
}

// NewAdminController は、controller を作る。
func NewAdminController(useCase AdminUseCase, clientIP ClientIPOf) *AdminController {
	return &AdminController{useCase: useCase, clientIP: clientIP}
}

// requireAdmin は、ログイン中の利用者が管理者でなければ 403 にする。役割は、要求ごとに DB から読んだ値(降格や停止がすぐ効く)。
func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		user, userError := httpx.UserFrom(request.Context())
		if userError != nil {
			httpx.WriteError(request.Context(), writer, userError)
			return
		}
		if user.Role != "admin" {
			httpx.WriteError(request.Context(), writer, apperror.Forbidden("管理者だけが使えます"))
			return
		}
		next.ServeHTTP(writer, request)
	})
}

// Register は、API を登録する。
func (ctrl *AdminController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(requireAdmin(httpx.Wrap(handler))))
	}
	const base = "/api/v1/admin"
	route("GET "+base+"/overview", ctrl.overview)
	route("GET "+base+"/users", ctrl.listUsers)
	route("GET "+base+"/users/{user_id}", ctrl.getUser)
	route("POST "+base+"/users/{user_id}/ban", ctrl.userAction(ctrl.useCase.Ban))
	route("POST "+base+"/users/{user_id}/unban", ctrl.userAction(ctrl.useCase.Unban))
	route("POST "+base+"/users/{user_id}/unlock", ctrl.userAction(ctrl.useCase.Unlock))
	route("PUT "+base+"/users/{user_id}/role", ctrl.setRole)
	route("POST "+base+"/users/{user_id}/password-reset", ctrl.resetPassword)
	route("GET "+base+"/users/{user_id}/quota", ctrl.getUserQuota)
	route("PUT "+base+"/users/{user_id}/quota", ctrl.setUserQuota)
	route("GET "+base+"/quota-defaults", ctrl.getDefaults)
	route("PUT "+base+"/quota-defaults", ctrl.setDefaults)
	route("GET "+base+"/invitations", ctrl.listInvitations)
	route("POST "+base+"/invitations", ctrl.createInvitation)
	route("DELETE "+base+"/invitations/{invitation_id}", ctrl.revokeInvitation)
	route("GET "+base+"/login-events", ctrl.listLoginEvents)
	route("GET "+base+"/workloads", ctrl.listWorkloads)
	route("GET "+base+"/security/suspicious-ips", ctrl.listSuspicious)
	route("GET "+base+"/security/blocked-ips", ctrl.listBlocks)
	route("POST "+base+"/security/blocked-ips", ctrl.addBlock)
	route("DELETE "+base+"/security/blocked-ips/{block_id}", ctrl.removeBlock)
	route("GET "+base+"/security/audit-logs", ctrl.listAudit)
}

// actor は、操作している管理者と接続元を返す。
func (ctrl *AdminController) actor(request *http.Request) (service.Actor, error) {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return service.Actor{}, userError
	}
	return service.Actor{ID: user.ID, Name: user.Name, IP: ctrl.clientIP.Of(request)}, nil
}

// intQuery は、整数の問い合わせの値を読む(無ければ 0。数字でなければ 400)。
func intQuery(request *http.Request, name string) (int, error) {
	text := request.URL.Query().Get(name)
	if text == "" {
		return 0, nil
	}
	value, parseError := strconv.Atoi(text)
	if parseError != nil {
		return 0, apperror.InvalidRequest(name + " は整数にしてください")
	}
	return value, nil
}

// overview は、全体の概要を返す。
func (ctrl *AdminController) overview(writer http.ResponseWriter, request *http.Request) error {
	view, overviewError := ctrl.useCase.Overview(request.Context())
	if overviewError != nil {
		return overviewError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// listUsers は、利用者の一覧を返す。
func (ctrl *AdminController) listUsers(writer http.ResponseWriter, request *http.Request) error {
	limit, limitError := intQuery(request, "limit")
	if limitError != nil {
		return limitError
	}
	page, listError := ctrl.useCase.ListUsers(request.Context(), request.URL.Query().Get("q"), limit, request.URL.Query().Get("cursor"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, page)
}

// getUser は、利用者 1 人を返す。
func (ctrl *AdminController) getUser(writer http.ResponseWriter, request *http.Request) error {
	view, getError := ctrl.useCase.GetUser(request.Context(), request.PathValue("user_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// userAction は、利用者に対する操作(BAN、解除、ロックの解除)の入口を作る。
func (ctrl *AdminController) userAction(action func(ctx context.Context, actor service.Actor, userID string) (service.UserView, error)) httpx.Handler {
	return func(writer http.ResponseWriter, request *http.Request) error {
		actor, actorError := ctrl.actor(request)
		if actorError != nil {
			return actorError
		}
		view, actionError := action(request.Context(), actor, request.PathValue("user_id"))
		if actionError != nil {
			return actionError
		}
		return httpx.WriteJSON(writer, http.StatusOK, view)
	}
}

// setRole は、管理者の付け外しをする。
func (ctrl *AdminController) setRole(writer http.ResponseWriter, request *http.Request) error {
	var content struct {
		Role string `json:"role"`
	}
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	view, setError := ctrl.useCase.SetRole(request.Context(), actor, request.PathValue("user_id"), content.Role)
	if setError != nil {
		return setError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// resetPassword は、一時のパスワードを発行する。応答は 1 回だけ見せるので、キャッシュさせない。
func (ctrl *AdminController) resetPassword(writer http.ResponseWriter, request *http.Request) error {
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	temporary, resetError := ctrl.useCase.ResetPassword(request.Context(), actor, request.PathValue("user_id"))
	if resetError != nil {
		return resetError
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, temporary)
}

// getUserQuota は、利用者の上限と使用量と上書きを返す。
func (ctrl *AdminController) getUserQuota(writer http.ResponseWriter, request *http.Request) error {
	view, getError := ctrl.useCase.GetUserQuota(request.Context(), request.PathValue("user_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// setUserQuota は、利用者の上限の上書きを置き換える。
func (ctrl *AdminController) setUserQuota(writer http.ResponseWriter, request *http.Request) error {
	var overrides model.QuotaOverrides
	if decodeError := httpx.DecodeJSON(request, &overrides); decodeError != nil {
		return decodeError
	}
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	view, setError := ctrl.useCase.SetUserQuota(request.Context(), actor, request.PathValue("user_id"), overrides)
	if setError != nil {
		return setError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// getDefaults は、全体の既定の上限を返す。
func (ctrl *AdminController) getDefaults(writer http.ResponseWriter, request *http.Request) error {
	defaults, getError := ctrl.useCase.GetDefaults(request.Context())
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, defaults)
}

// setDefaults は、全体の既定の上限を置き換える。
func (ctrl *AdminController) setDefaults(writer http.ResponseWriter, request *http.Request) error {
	var defaults model.QuotaOverrides
	if decodeError := httpx.DecodeJSON(request, &defaults); decodeError != nil {
		return decodeError
	}
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	saved, setError := ctrl.useCase.SetDefaults(request.Context(), actor, defaults)
	if setError != nil {
		return setError
	}
	return httpx.WriteJSON(writer, http.StatusOK, saved)
}

// createInvitation は、招待を作る。コードは、この応答でだけ分かるので、キャッシュさせない。
func (ctrl *AdminController) createInvitation(writer http.ResponseWriter, request *http.Request) error {
	var content struct {
		ExpiresInHours int    `json:"expires_in_hours"`
		Note           string `json:"note"`
	}
	if decodeError := httpx.DecodeOptionalJSON(request, &content); decodeError != nil {
		return decodeError
	}
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	created, createError := ctrl.useCase.CreateInvitation(request.Context(), actor, content.ExpiresInHours, content.Note)
	if createError != nil {
		return createError
	}
	return httpx.WriteSecretJSON(writer, http.StatusCreated, created)
}

// listInvitations は、招待の一覧を返す。
func (ctrl *AdminController) listInvitations(writer http.ResponseWriter, request *http.Request) error {
	limit, limitError := intQuery(request, "limit")
	if limitError != nil {
		return limitError
	}
	page, listError := ctrl.useCase.ListInvitations(request.Context(), limit, request.URL.Query().Get("cursor"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, page)
}

// revokeInvitation は、招待を取り消す(204)。
func (ctrl *AdminController) revokeInvitation(writer http.ResponseWriter, request *http.Request) error {
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	if revokeError := ctrl.useCase.RevokeInvitation(request.Context(), actor, request.PathValue("invitation_id")); revokeError != nil {
		return revokeError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// listLoginEvents は、全員のログイン履歴を返す。
func (ctrl *AdminController) listLoginEvents(writer http.ResponseWriter, request *http.Request) error {
	limit, limitError := intQuery(request, "limit")
	if limitError != nil {
		return limitError
	}
	query := request.URL.Query()
	page, listError := ctrl.useCase.ListLoginEvents(request.Context(), query.Get("result"), query.Get("user_name"), limit, query.Get("cursor"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, page)
}

// listWorkloads は、全員のワークロードの一覧を返す。
func (ctrl *AdminController) listWorkloads(writer http.ResponseWriter, request *http.Request) error {
	limit, limitError := intQuery(request, "limit")
	if limitError != nil {
		return limitError
	}
	query := request.URL.Query()
	page, listError := ctrl.useCase.ListWorkloads(request.Context(), query.Get("q"), query.Get("user_id"), limit, query.Get("cursor"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, page)
}

// listSuspicious は、失敗の多い IP を返す。
func (ctrl *AdminController) listSuspicious(writer http.ResponseWriter, request *http.Request) error {
	hours, hoursError := intQuery(request, "hours")
	if hoursError != nil {
		return hoursError
	}
	minFailures, minError := intQuery(request, "min_failures")
	if minError != nil {
		return minError
	}
	views, listError := ctrl.useCase.ListSuspicious(request.Context(), hours, minFailures)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// listBlocks は、ブロックの一覧を返す。
func (ctrl *AdminController) listBlocks(writer http.ResponseWriter, request *http.Request) error {
	views, listError := ctrl.useCase.ListBlocks(request.Context())
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// addBlock は、IP をブロックする(201)。
func (ctrl *AdminController) addBlock(writer http.ResponseWriter, request *http.Request) error {
	var content struct {
		Network        string `json:"network"`
		Reason         string `json:"reason"`
		ExpiresInHours int    `json:"expires_in_hours"`
	}
	if decodeError := httpx.DecodeJSON(request, &content); decodeError != nil {
		return decodeError
	}
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	view, addError := ctrl.useCase.AddBlock(request.Context(), actor, content.Network, content.Reason, content.ExpiresInHours)
	if addError != nil {
		return addError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, view)
}

// removeBlock は、ブロックを解く(204)。
func (ctrl *AdminController) removeBlock(writer http.ResponseWriter, request *http.Request) error {
	actor, actorError := ctrl.actor(request)
	if actorError != nil {
		return actorError
	}
	if removeError := ctrl.useCase.RemoveBlock(request.Context(), actor, request.PathValue("block_id")); removeError != nil {
		return removeError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// listAudit は、監査ログを返す(読むだけ。変える API は無い)。
func (ctrl *AdminController) listAudit(writer http.ResponseWriter, request *http.Request) error {
	limit, limitError := intQuery(request, "limit")
	if limitError != nil {
		return limitError
	}
	query := request.URL.Query()
	page, listError := ctrl.useCase.ListAudit(request.Context(), query.Get("action"), limit, query.Get("cursor"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, page)
}
