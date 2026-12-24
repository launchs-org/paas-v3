package service

import (
	"context"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/repository"
)

// List は、プロジェクトのワークロードを、作った順に返す。
func (svc *WorkloadService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	entries, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	workloads, workloadsError := svc.runtime.ListWorkloads(ctx, project.TenantID)
	if workloadsError != nil {
		return nil, runtime.ToAppError(workloadsError)
	}
	routes, routesError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if routesError != nil {
		return nil, runtime.ToAppError(routesError)
	}
	byID := map[string]runtime.Workload{}
	for _, workload := range workloads {
		byID[workload.ID] = workload
	}
	views := make([]View, 0, len(entries))
	for _, entry := range entries {
		workload, found := byID[entry.ID]
		if !found {
			continue
		}
		view, viewError := svc.viewOf(ctx, workload, routes)
		if viewError != nil {
			return nil, viewError
		}
		views = append(views, view)
	}
	return views, nil
}

// Get は、ワークロードを 1 つ返す。他のプロジェクトのものは 404。
func (svc *WorkloadService) Get(ctx context.Context, userID string, projectID string, workloadID string) (View, error) {
	project, entry, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	_ = entry
	return svc.view(ctx, project, workload)
}

// load は、プロジェクトとワークロードを確かめて、台帳と runtime の両方を読む。
// 台帳にあって runtime に無い(消えた)ものは、台帳から消して 404 にする。
func (svc *WorkloadService) load(ctx context.Context, userID string, projectID string, workloadID string) (model.Project, repository.Entry, runtime.Workload, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return model.Project{}, repository.Entry{}, runtime.Workload{}, projectError
	}
	entry, findError := svc.store.Find(ctx, project.ID, workloadID)
	if errors.Is(findError, repository.ErrNotFound) {
		return model.Project{}, repository.Entry{}, runtime.Workload{}, apperror.NotFound()
	}
	if findError != nil {
		return model.Project{}, repository.Entry{}, runtime.Workload{}, apperror.Internal(findError)
	}
	workload, getError := svc.runtime.GetWorkload(ctx, entry.ID)
	if getError != nil {
		return model.Project{}, repository.Entry{}, runtime.Workload{}, runtime.ToAppError(getError)
	}
	return project, entry, workload, nil
}

// Values は、環境変数と設定ファイルを、値も含めて返す(秘密の値を含むので、読む専用の API だけが使う)。
func (svc *WorkloadService) Values(ctx context.Context, userID string, projectID string, workloadID string) (runtime.SpecInput, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return runtime.SpecInput{}, loadError
	}
	return svc.currentSpec(ctx, workload)
}
