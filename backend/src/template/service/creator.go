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
func (creator *serviceCreator) CreateVolume(ctx context.Context, userID string, projectID string, input volumeservice.CreateInput) (volumeservice.View, error) {
	return creator.volumes.Create(ctx, userID, projectID, input)
}

// CreateRoute は、ルート(公開 URL の path 1 件)を作る。
func (creator *serviceCreator) CreateRoute(ctx context.Context, userID string, projectID string, target routeservice.Target) error {
	_, createError := creator.routes.Create(ctx, userID, projectID, target)
	return createError
}

// Names は、プロジェクトにすでにあるワークロードとボリュームの名前を返す。
func (creator *serviceCreator) Names(ctx context.Context, userID string, projectID string) (ExistingNames, error) {
	names := ExistingNames{Workloads: map[string]bool{}, Volumes: map[string]bool{}}
	workloads, workloadsError := creator.workloads.List(ctx, userID, projectID)
	if workloadsError != nil {
		return ExistingNames{}, workloadsError
	}
	for _, workload := range workloads {
		names.Workloads[workload.Name] = true
	}
	volumes, volumesError := creator.volumes.List(ctx, userID, projectID)
	if volumesError != nil {
		return ExistingNames{}, volumesError
	}
	for _, volume := range volumes {
		names.Volumes[volume.Name] = true
	}
	return names, nil
}

// HostTaken は、公開 URL の名前が、どこかで使われているかを返す。
func (creator *serviceCreator) HostTaken(ctx context.Context, name string) (bool, error) {
	return creator.routes.HostTaken(ctx, name)
}
