package service

import (
	"context"
	"sort"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// AccessQuery は、アクセスログの条件。空のものは、絞り込まない。
type AccessQuery struct {
	// Length は、直前のどれだけを見るか。
	Length time.Duration
	// Status は、404 のような番号か、4xx のような種類。Path は、パスの前方一致。
	Status string
	Path   string
	// Limit は、返す数の上限。
	Limit int
}

// AccessLogs は、公開 URL のアクセスログ。
type AccessLogs struct {
	// Items は、新しい順の記録。
	Items []runtime.AccessLogEntry `json:"items"`
	// HasMore は、件数の上限で切ったか(まだ古いものがあるか)。
	HasMore bool `json:"has_more"`
}

// AccessLogs は、公開 URL に届いた呼びかけの記録を、新しい順に返す。
// runtime の Route は path ごとに分かれているので、それぞれから上限まで読み、1 つの一覧にまとめる。
func (svc *RouteService) AccessLogs(ctx context.Context, userID string, projectID string, name string, query AccessQuery) (AccessLogs, error) {
	view, getError := svc.Get(ctx, userID, projectID, name)
	if getError != nil {
		return AccessLogs{}, getError
	}
	condition := runtime.AccessLogQuery{Since: svc.clock().Add(-query.Length), Status: query.Status, Path: query.Path, Limit: query.Limit}
	logs := AccessLogs{Items: []runtime.AccessLogEntry{}}
	routeIDs, idsError := svc.logRouteIDs(ctx, userID, projectID, view)
	if idsError != nil {
		return AccessLogs{}, idsError
	}
	for _, routeID := range routeIDs {
		entries, more, logsError := svc.runtime.RouteAccessLogs(ctx, routeID, condition)
		if runtime.IsStatus(logsError, 404) {
			continue // 一覧を読んだ後に、path が消された
		}
		if logsError != nil {
			return AccessLogs{}, runtime.ToAppError(logsError)
		}
		logs.Items = append(logs.Items, entries...)
		logs.HasMore = logs.HasMore || more
	}
	sort.SliceStable(logs.Items, func(left int, right int) bool { return logs.Items[left].Time.After(logs.Items[right].Time) })
	if len(logs.Items) > query.Limit {
		logs.Items, logs.HasMore = logs.Items[:query.Limit], true
	}
	return logs, nil
}

// logRouteIDs は、公開 URL のログを読む Route(追加の URL の側も含む)の ID を返す。
func (svc *RouteService) logRouteIDs(ctx context.Context, userID string, projectID string, view View) ([]string, error) {
	routeIDs := make([]string, 0, len(view.Paths))
	for _, path := range view.Paths {
		routeIDs = append(routeIDs, path.ID)
	}
	if view.Alias == "" {
		return routeIDs, nil
	}
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	routes, listError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if listError != nil {
		return nil, runtime.ToAppError(listError)
	}
	for _, route := range routes {
		if route.Host == view.Alias {
			routeIDs = append(routeIDs, route.ID)
		}
	}
	return routeIDs, nil
}
