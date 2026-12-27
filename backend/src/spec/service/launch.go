package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// LaunchInput は、spec をワークロードとして起動するときに決めるもの。
type LaunchInput struct {
	// Name は、ワークロードの名前。
	Name string
	// CPUMillis と MemoryMB は 1 台の大きさ(0 は既定)。Count は、台数(0 は 1)。
	CPUMillis int
	MemoryMB  int
	Count     int
	// Volumes は、ボリュームをつなぐ場所ごとの、ボリュームの名前。
	Volumes map[string]string
	// Ports は、起動するワークロードのサービス(ポート)。nil なら spec のもの。spec は変えない。
	Ports *[]runtime.Port
}

// Launch は、spec の今の版から、ワークロードを作る。
func (svc *SpecService) Launch(ctx context.Context, userID string, projectID string, specID string, input LaunchInput) (workloadservice.View, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return workloadservice.View{}, loadError
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return workloadservice.View{}, openError
	}
	content.Resources = &runtime.Resources{CPUMillis: input.CPUMillis, MemoryMiB: input.MemoryMB}
	if input.Ports != nil {
		content.Ports = *input.Ports
	}
	mounts := content.Mounts
	content.Mounts = nil
	for _, mount := range mounts {
		volume := input.Volumes[mount.Path]
		if volume == "" {
			return workloadservice.View{}, apperror.InvalidRequest(mount.Path + " に使うボリュームを選んでください")
		}
		mount.Volume = volume
		content.Mounts = append(content.Mounts, mount)
	}
	return svc.workloads.Create(ctx, userID, projectID, workloadservice.CreateInput{Name: input.Name, Spec: content, Count: max(input.Count, 1), SpecID: spec.ID, SpecVersion: spec.Version})
}

// ApplyInput は、版を適用するときに決めるもの。
type ApplyInput struct {
	// WorkloadID は、適用する先。
	WorkloadID string
	// Version は、適用する版(0 は最新)。
	Version int
	// Reset は、ワークロードの上書きを捨てて、版のとおりにする。
	Reset bool
}

// Apply は、ワークロードに版を適用する。古い版を選んだときは、自動の入れ替えを止める(すぐ上書きされないように)。
func (svc *SpecService) Apply(ctx context.Context, userID string, projectID string, specID string, input ApplyInput) (workloadservice.View, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return workloadservice.View{}, loadError
	}
	version := input.Version
	if version == 0 {
		version = spec.Version
	}
	view, replaceError := svc.replace(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: version, reset: input.Reset}, input.WorkloadID)
	if replaceError != nil {
		return workloadservice.View{}, replaceError
	}
	state, stateError := svc.store.State(ctx, projectID, input.WorkloadID)
	if stateError != nil {
		return workloadservice.View{}, convert(stateError)
	}
	state.Follow = state.Follow && version == spec.Version
	state.RollingVersion, state.FailedVersion = 0, 0
	if saveError := svc.store.SetState(ctx, state); saveError != nil {
		return workloadservice.View{}, apperror.Internal(saveError)
	}
	return view, nil
}
