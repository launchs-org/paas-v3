package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// Create は、公開 URL(host)を作り、最初の path の届け先を登録する。名前が空なら、自動で決める。
// 同じ名前の host が、このプロジェクトにすでにあれば、path を足す(他のプロジェクトのものなら 409)。追加の URL があれば、そちらにも足す。
func (svc *RouteService) Create(ctx context.Context, userID string, projectID string, target Target) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	if target.Name == "" {
		target.Name = generateName()
	}
	if createError := svc.createPath(ctx, project, target); createError != nil {
		return View{}, createError
	}
	view, getError := svc.get(ctx, project.ID, project.TenantID, target.Name)
	if getError != nil || target.Alias == "" || view.Alias != "" {
		return view, getError
	}
	if aliasError := svc.addAlias(ctx, project, view, target.Alias); aliasError != nil {
		return View{}, aliasError
	}
	return svc.get(ctx, project.ID, project.TenantID, target.Name)
}

// createPath は、公開 URL の host に path を 1 件作る。追加の URL があれば、同じ path を作る。
func (svc *RouteService) createPath(ctx context.Context, project projectmodel.Project, target Target) error {
	if nameError := ValidateName(target.Name); nameError != nil {
		return nameError
	}
	if targetError := svc.checkTarget(ctx, project.ID, target.WorkloadID); targetError != nil {
		return targetError
	}
	host := svc.hostOf(target.Name)
	claimed, claimError := svc.claim(ctx, host, project.ID)
	if claimError != nil {
		return claimError
	}
	request := runtime.CreateRouteRequest{Host: host, Path: target.Path, WorkloadID: target.WorkloadID, Port: target.Port}
	if _, createError := svc.runtime.CreateRoute(ctx, project.TenantID, request); createError != nil {
		if claimed {
			_ = svc.hosts.Release(ctx, host) // 作れなかった host の控えは戻す。失敗しても、同じ名前でやり直せる(同じプロジェクトの控え)
		}
		return runtime.ToAppError(createError)
	}
	alias, aliasError := svc.aliasHost(ctx, project.ID, target.Name)
	if aliasError != nil || alias == "" {
		return aliasError
	}
	request.Host = alias
	if _, createError := svc.runtime.CreateRoute(ctx, project.TenantID, request); createError != nil {
		return runtime.ToAppError(createError)
	}
	return nil
}

// AddPath は、公開 URL(host)に path を足す。host が無ければ 404。
func (svc *RouteService) AddPath(ctx context.Context, userID string, projectID string, target Target) (View, error) {
	name := target.Name
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	if _, getError := svc.get(ctx, project.ID, project.TenantID, name); getError != nil {
		return View{}, getError
	}
	return svc.Create(ctx, userID, projectID, target)
}

// get は、host 1 つのルートを返す。無ければ 404。
func (svc *RouteService) get(ctx context.Context, projectID string, tenantID string, name string) (View, error) {
	routes, listError := svc.runtime.ListRoutes(ctx, tenantID)
	if listError != nil {
		return View{}, runtime.ToAppError(listError)
	}
	names, namesError := svc.workloadNames(ctx, projectID)
	if namesError != nil {
		return View{}, namesError
	}
	aliases, aliasError := svc.hosts.Aliases(ctx, projectID)
	if aliasError != nil {
		return View{}, apperror.Internal(aliasError)
	}
	for _, view := range svc.group(routes, names, aliases) {
		if view.Name == name {
			return view, nil
		}
	}
	return View{}, apperror.NotFound()
}

// Get は、公開 URL 1 つを返す。
func (svc *RouteService) Get(ctx context.Context, userID string, projectID string, name string) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	return svc.get(ctx, project.ID, project.TenantID, name)
}

// ownRoute は、Route がこのプロジェクト(Tenant)のものかを確かめる。他のものは 404。
func (svc *RouteService) ownRoute(ctx context.Context, tenantID string, routeID string) (runtime.Route, error) {
	route, getError := svc.runtime.GetRoute(ctx, routeID)
	if getError != nil {
		return runtime.Route{}, runtime.ToAppError(getError)
	}
	if route.TenantID != tenantID {
		return runtime.Route{}, apperror.NotFound()
	}
	return route, nil
}

// Retarget は、path の届け先(ワークロードとポート)を付け替える。
func (svc *RouteService) Retarget(ctx context.Context, userID string, projectID string, routeID string, target Target) error {
	workloadID, port := target.WorkloadID, target.Port
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	route, ownError := svc.ownRoute(ctx, project.TenantID, routeID)
	if ownError != nil {
		return ownError
	}
	if workloadID != "" {
		if targetError := svc.checkTarget(ctx, project.ID, workloadID); targetError != nil {
			return targetError
		}
	}
	change := runtime.UpdateRouteRequest{WorkloadID: workloadID, Port: port}
	if _, updateError := svc.runtime.UpdateRoute(ctx, routeID, change); updateError != nil {
		return runtime.ToAppError(updateError)
	}
	other, twinError := svc.twin(ctx, project, route)
	if twinError != nil || other == nil {
		return twinError
	}
	if _, updateError := svc.runtime.UpdateRoute(ctx, other.ID, change); updateError != nil {
		return runtime.ToAppError(updateError)
	}
	return nil
}

// DeletePath は、path を 1 件消す。
func (svc *RouteService) DeletePath(ctx context.Context, userID string, projectID string, routeID string) error {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	route, ownError := svc.ownRoute(ctx, project.TenantID, routeID)
	if ownError != nil {
		return ownError
	}
	other, twinError := svc.twin(ctx, project, route)
	if twinError != nil {
		return twinError
	}
	if deleteError := svc.runtime.DeleteRoute(ctx, routeID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		return runtime.ToAppError(deleteError)
	}
	if other != nil {
		if deleteError := svc.runtime.DeleteRoute(ctx, other.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
			return runtime.ToAppError(deleteError)
		}
	}
	svc.releaseIfEmpty(ctx, project, route.Host, routeID)
	return nil
}

// releaseIfEmpty は、host の path がもう残っていなければ、host の控えを消す(使えるようにする)。失敗は、控えが残るだけで、害は無い。
func (svc *RouteService) releaseIfEmpty(ctx context.Context, project projectmodel.Project, host string, removedID string) {
	routes, listError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if listError != nil {
		return
	}
	for _, other := range routes {
		if other.Host == host && other.ID != removedID {
			return
		}
	}
	_ = svc.hosts.Release(ctx, host) // 控えが残るだけ
}

// Delete は、公開 URL(host)を、path ごと消す。
func (svc *RouteService) Delete(ctx context.Context, userID string, projectID string, name string) error {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	view, getError := svc.get(ctx, project.ID, project.TenantID, name)
	if getError != nil {
		return getError
	}
	if aliasError := svc.dropAlias(ctx, project, name); aliasError != nil {
		return aliasError
	}
	for _, path := range view.Paths {
		if deleteError := svc.runtime.DeleteRoute(ctx, path.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
			return runtime.ToAppError(deleteError)
		}
	}
	_ = svc.hosts.Release(ctx, svc.hostOf(name)) // 控えが残るだけ
	return nil
}
