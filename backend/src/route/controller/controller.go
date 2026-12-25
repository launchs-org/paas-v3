// Package controller は、ルート(公開 URL)の API の入口を持つ。
package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/base/period"
	"github.com/launchs-org/paas-v3/src/route/service"
)

// RouteUseCase は、controller が使う手順(service が満たす)。
type RouteUseCase interface {
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Get(ctx context.Context, userID string, projectID string, name string) (service.View, error)
	Create(ctx context.Context, userID string, projectID string, target service.Target) (service.View, error)
	AddPath(ctx context.Context, userID string, projectID string, target service.Target) (service.View, error)
	Retarget(ctx context.Context, userID string, projectID string, routeID string, target service.Target) error
	DeletePath(ctx context.Context, userID string, projectID string, routeID string) error
	Delete(ctx context.Context, userID string, projectID string, name string) error
	SetAlias(ctx context.Context, userID string, projectID string, name string, alias string) (service.View, error)
	RemoveAlias(ctx context.Context, userID string, projectID string, name string) error
	AccessLogs(ctx context.Context, userID string, projectID string, name string, query service.AccessQuery) (service.AccessLogs, error)
}

// RouteController は、ルートの API の入口。
type RouteController struct {
	// useCase は、手順。
	useCase RouteUseCase
}

// NewRouteController は、controller を作る。
func NewRouteController(useCase RouteUseCase) *RouteController {
	return &RouteController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *RouteController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}/routes"
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	route("GET "+base, ctrl.list)
	route("POST "+base, ctrl.create)
	route("GET "+base+"/{name}", ctrl.get)
	route("DELETE "+base+"/{name}", ctrl.remove)
	route("POST "+base+"/{name}/paths", ctrl.addPath)
	route("PATCH "+base+"/{name}/paths/{route_id}", ctrl.retarget)
	route("DELETE "+base+"/{name}/paths/{route_id}", ctrl.removePath)
	route("GET "+base+"/{name}/access-logs", ctrl.accessLogs)
	route("PUT "+base+"/{name}/alias", ctrl.setAlias)
	route("DELETE "+base+"/{name}/alias", ctrl.removeAlias)
}

// pathBody は、path と届け先の本文。
type pathBody struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	WorkloadID string `json:"workload_id"`
	Port       string `json:"port"`
	// Alias は、作るときに付ける追加の名前(任意)。
	Alias string `json:"alias"`
}

// userID は、ログイン中の利用者の ID を返す。
func userID(request *http.Request) (string, error) {
	user, userError := httpx.UserFrom(request.Context())
	return user.ID, userError
}

// list は、ルートの一覧を返す。
func (ctrl *RouteController) list(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	views, listError := ctrl.useCase.List(request.Context(), user, request.PathValue("project_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// get は、ルートを 1 つ返す。
func (ctrl *RouteController) get(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, getError := ctrl.useCase.Get(request.Context(), user, request.PathValue("project_id"), request.PathValue("name"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// create は、公開 URL を作る(202)。
func (ctrl *RouteController) create(writer http.ResponseWriter, request *http.Request) error {
	var body pathBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, createError := ctrl.useCase.Create(request.Context(), user, request.PathValue("project_id"), service.Target{Name: body.Name, Path: body.Path, WorkloadID: body.WorkloadID, Port: body.Port, Alias: body.Alias})
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// addPath は、公開 URL に path を足す(202)。
func (ctrl *RouteController) addPath(writer http.ResponseWriter, request *http.Request) error {
	var body pathBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, addError := ctrl.useCase.AddPath(request.Context(), user, request.PathValue("project_id"), service.Target{Name: request.PathValue("name"), Path: body.Path, WorkloadID: body.WorkloadID, Port: body.Port})
	if addError != nil {
		return addError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// retarget は、path の届け先を付け替える(202)。
func (ctrl *RouteController) retarget(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		WorkloadID string `json:"workload_id"`
		Port       string `json:"port"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	if retargetError := ctrl.useCase.Retarget(request.Context(), user, request.PathValue("project_id"), request.PathValue("route_id"), service.Target{WorkloadID: body.WorkloadID, Port: body.Port}); retargetError != nil {
		return retargetError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// removePath は、path を 1 件消す(202)。
func (ctrl *RouteController) removePath(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	if deleteError := ctrl.useCase.DeletePath(request.Context(), user, request.PathValue("project_id"), request.PathValue("route_id")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// remove は、公開 URL を path ごと消す(202)。
func (ctrl *RouteController) remove(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	if deleteError := ctrl.useCase.Delete(request.Context(), user, request.PathValue("project_id"), request.PathValue("name")); deleteError != nil {
		return deleteError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}

// maxAccessLogs は、アクセスログを 1 回に返す数の上限(runtime の上限と同じ)。defaultAccessLogs は、省いたときの数。
const (
	maxAccessLogs     = 1000
	defaultAccessLogs = 100
)

// accessQueryOf は、問い合わせの値を、アクセスログの条件にする。status の形は runtime が確かめる。
func accessQueryOf(request *http.Request) (service.AccessQuery, error) {
	values := request.URL.Query()
	length, periodError := period.Parse(values.Get("range"))
	if periodError != nil {
		return service.AccessQuery{}, periodError
	}
	query := service.AccessQuery{Length: length, Status: values.Get("status"), Path: values.Get("path"), Limit: defaultAccessLogs}
	if limit := values.Get("limit"); limit != "" {
		number, parseError := strconv.Atoi(limit)
		if parseError != nil || number < 1 || number > maxAccessLogs {
			return service.AccessQuery{}, apperror.InvalidRequest("limit は 1 〜 1000 の数字にしてください")
		}
		query.Limit = number
	}
	return query, nil
}

// accessLogs は、公開 URL に届いた呼びかけの記録を返す。
func (ctrl *RouteController) accessLogs(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	query, queryError := accessQueryOf(request)
	if queryError != nil {
		return queryError
	}
	logs, logsError := ctrl.useCase.AccessLogs(request.Context(), user, request.PathValue("project_id"), request.PathValue("name"), query)
	if logsError != nil {
		return logsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, logs)
}

// setAlias は、公開 URL に追加の名前を付ける。
func (ctrl *RouteController) setAlias(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		Alias string `json:"alias"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	view, setError := ctrl.useCase.SetAlias(request.Context(), user, request.PathValue("project_id"), request.PathValue("name"), body.Alias)
	if setError != nil {
		return setError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, view)
}

// removeAlias は、追加の URL を外す。
func (ctrl *RouteController) removeAlias(writer http.ResponseWriter, request *http.Request) error {
	user, userError := userID(request)
	if userError != nil {
		return userError
	}
	if removeError := ctrl.useCase.RemoveAlias(request.Context(), user, request.PathValue("project_id"), request.PathValue("name")); removeError != nil {
		return removeError
	}
	writer.WriteHeader(http.StatusAccepted)
	return nil
}
