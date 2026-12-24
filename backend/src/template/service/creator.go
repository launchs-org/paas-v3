package service

import (
	"context"

	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	volumeservice "github.com/launchs-org/paas-v3/src/volume/service"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// serviceCreator は、3 つの service をまとめて、Creator として使えるようにする。
type serviceCreator struct {
	// workloads、volumes、routes は、それぞれの service。
	workloads *workloadservice.WorkloadService
	volumes   *volumeservice.VolumeService
	routes    *routeservice.RouteService
}

// NewCreator は、ワークロードとボリュームとルートの service から Creator を作る。
func NewCreator(workloads *workloadservice.WorkloadService, volumes *volumeservice.VolumeService, routes *routeservice.RouteService) Creator {
	return &serviceCreator{workloads: workloads, volumes: volumes, routes: routes}
}

// CreateWorkload は、ワークロードを作る。
func (creator *serviceCreator) CreateWorkload(ctx context.Context, userID string, projectID string, input workloadservice.CreateInput) (workloadservice.View, error) {
	return creator.workloads.Create(ctx, userID, projectID, input)
}

// CreateVolume は、ボリュームを作る。
func (creator *serviceCreator) CreateVolume(ctx context.Context, userID string, projectID string, name string, sizeMB int, shared bool) (volumeservice.View, error) {
	return creator.volumes.Create(ctx, userID, projectID, name, sizeMB, shared)
}

// CreateRoute は、ルート(公開 URL の path 1 件)を作る。
func (creator *serviceCreator) CreateRoute(ctx context.Context, userID string, projectID string, name string, path string, workloadID string, port string) error {
	_, createError := creator.routes.Create(ctx, userID, projectID, name, path, workloadID, port)
	return createError
}
