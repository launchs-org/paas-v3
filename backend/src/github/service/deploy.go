package service

import (
	"context"
	"slices"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/github/model"
	jobmodel "github.com/launchs-org/paas-v3/src/job/model"
	jobservice "github.com/launchs-org/paas-v3/src/job/service"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	volumeservice "github.com/launchs-org/paas-v3/src/volume/service"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// deploy は、最初のビルドが終わった後、ボリューム、ワークロード、ルートの順に作る(既にあるワークロードの service を通すので、上限の確認も通る)。
// できたものは、できるたびに記録するので、途中で止まっても、続きから作る。やり直しても同じ結果になる失敗は、利用者に見せる文を残して failed にする。
func (patrol *Patrol) deploy(ctx context.Context, link *model.Link, projectID string) error {
	link.NextCheckAt = patrol.clock().Add(deployingInterval)
	setup, setupError := patrol.openSetup(*link)
	if setupError != nil {
		link.Fail(model.StageDeploy, "作る内容を読めませんでした。結び付けを解除して、作り直してください。")
		return nil //nolint:nilerr // 失敗は、結び付けの状態(failed)として記録する。見回りの失敗にはしない
	}
	deployError := patrol.createAll(ctx, link, projectID, setup)
	if deployError == nil {
		link.GoLive(link.DeployedCommit)
		link.Progress = model.Progress{}
		link.NextCheckAt = patrol.clock().Add(liveInterval)
		return nil
	}
	if permanent(deployError) {
		link.Fail(model.StageDeploy, "ワークロードを作れませんでした。"+userMessage(deployError))
		return nil
	}
	return deployError
}

// createAll は、答えの「ビルドの後にすること」に従って、作る。作り終えたものは、記録を見て飛ばす。
func (patrol *Patrol) createAll(ctx context.Context, link *model.Link, projectID string, setup model.Setup) error {
	if setup.Launch == model.LaunchJob || setup.Launch == model.LaunchSpec {
		return patrol.createWithoutWorkload(ctx, link, projectID, setup)
	}
	return patrol.createWorkloadAndRoute(ctx, link, projectID, setup)
}

// createWithoutWorkload は、spec を保存し、job なら、その spec を動かすジョブを作る(押したときに動くもの。予定はジョブの画面で決める)。
func (patrol *Patrol) createWithoutWorkload(ctx context.Context, link *model.Link, projectID string, setup model.Setup) error {
	if link.Progress.SpecID == "" {
		view, createError := patrol.parts.Specs.Create(ctx, link.UserID, projectID, setup.Name, patrol.specContent(link, setup))
		if createError != nil {
			return createError
		}
		link.Progress.SpecID, link.SpecID = view.ID, view.ID
		if saveError := patrol.parts.Links.Record(ctx, *link); saveError != nil {
			return saveError
		}
	}
	if setup.Launch != model.LaunchJob {
		return nil
	}
	_, jobError := patrol.parts.Jobs.Create(ctx, link.UserID, projectID, jobservice.Input{Name: setup.Name, SpecID: link.SpecID, Command: setup.Command,
		CPUMillis: setup.CPUMillis, MemoryMB: setup.MemoryMB, Schedule: jobmodel.ScheduleInput{Kind: "manual"}})
	// 同じ名前がすでにあるのは、前の見回りが、作った後に記録できずに止まったとき。
	if isStatus(jobError, 409) {
		return nil
	}
	return jobError
}

// createWorkloadAndRoute は、ボリューム、ワークロード、ルートを順に作る。
func (patrol *Patrol) createWorkloadAndRoute(ctx context.Context, link *model.Link, projectID string, setup model.Setup) error {
	mounts, volumesError := patrol.ensureVolumes(ctx, link, projectID, setup)
	if volumesError != nil {
		return volumesError
	}
	if link.Progress.WorkloadID == "" {
		workloadID, workloadError := patrol.ensureWorkload(ctx, link, projectID, setup, mounts)
		if workloadError != nil {
			return workloadError
		}
		specID, specError := patrol.parts.Specs.OfWorkload(ctx, projectID, workloadID)
		if specError != nil {
			return specError
		}
		link.Progress.WorkloadID, link.WorkloadID, link.SpecID = workloadID, workloadID, specID
		if saveError := patrol.parts.Links.Record(ctx, *link); saveError != nil {
			return saveError
		}
	}
	if setup.Public != nil && !link.Progress.RouteDone {
		if routeError := patrol.ensureRoute(ctx, link, projectID, setup); routeError != nil {
			return routeError
		}
		link.Progress.RouteDone = true
		return patrol.parts.Links.Record(ctx, *link)
	}
	return nil
}

// specContent は、答えから、spec の中身(と、ワークロードに送る Spec のもと)を作る。
func (patrol *Patrol) specContent(link *model.Link, setup model.Setup) runtime.SpecInput {
	spec := runtime.SpecInput{Image: patrol.imageRef(link.ImageName, link.DeployedCommit)}
	// 環境変数と設定ファイルは、すべて秘密として送る(値は runtime が返さず、PaaS が暗号化して持つ)。
	for _, item := range setup.Env {
		spec.Env = append(spec.Env, runtime.EnvVarInput{Name: item.Name, Value: item.Value, Secret: true})
	}
	for _, file := range setup.Files {
		spec.Files = append(spec.Files, runtime.FileInput{Path: file.Path, Content: file.Content, Secret: true})
	}
	for _, port := range setup.Ports() {
		spec.Ports = append(spec.Ports, runtime.Port{Name: port.Name, Port: port.Port, Protocol: port.Protocol})
	}
	for _, data := range setup.Data {
		spec.Mounts = append(spec.Mounts, runtime.Mount{Path: data.Path})
	}
	// 公開するポートで受け付けられるようになるまで、「動いている」とみなさない(起動の途中で URL を開いて、つながらないことを防ぐ)。
	if setup.Public != nil {
		spec.HealthCheck = &runtime.HealthCheck{Readiness: &runtime.Probe{Type: "tcp", Port: model.PublicPortName}}
	}
	return spec
}

// ensureVolumes は、残すデータのボリュームを用意して、つなぎ先の一覧(Spec の mounts)を返す。新しく作るものは、作るたびに記録する。
func (patrol *Patrol) ensureVolumes(ctx context.Context, link *model.Link, projectID string, setup model.Setup) ([]runtime.Mount, error) {
	var mounts []runtime.Mount
	index := 0
	for _, data := range setup.Data {
		if data.VolumeID != "" {
			name, nameError := patrol.existingVolumeName(ctx, link.UserID, projectID, data.VolumeID)
			if nameError != nil {
				return nil, nameError
			}
			mounts = append(mounts, runtime.Mount{Volume: name, Path: data.Path})
			continue
		}
		name := volumeName(setup.Name, index)
		index++
		if _, created := link.Progress.Volumes[data.Path]; !created {
			volumeID, createError := patrol.createVolume(ctx, link.UserID, projectID, name, data.SizeMB)
			if createError != nil {
				return nil, createError
			}
			if link.Progress.Volumes == nil {
				link.Progress.Volumes = map[string]string{}
			}
			link.Progress.Volumes[data.Path] = volumeID
			if saveError := patrol.parts.Links.Record(ctx, *link); saveError != nil {
				return nil, saveError
			}
		}
		mounts = append(mounts, runtime.Mount{Volume: name, Path: data.Path})
	}
	return mounts, nil
}

// existingVolumeName は、つなぐ既存のボリュームの名前を返す(無ければ 404)。
func (patrol *Patrol) existingVolumeName(ctx context.Context, userID string, projectID string, volumeID string) (string, error) {
	volumes, listError := patrol.parts.Volumes.List(ctx, userID, projectID)
	if listError != nil {
		return "", listError
	}
	index := slices.IndexFunc(volumes, func(item volumeservice.View) bool { return item.ID == volumeID })
	if index < 0 {
		return "", apperror.NotFound()
	}
	return volumes[index].Name, nil
}

// createVolume は、ボリュームを作る。同じ名前がすでにあれば(前の見回りが、作った後に記録できずに止まったとき)、どこにもつながっていない同じ容量のものだけを、自分のものとして引き継ぐ。
func (patrol *Patrol) createVolume(ctx context.Context, userID string, projectID string, name string, sizeMB int) (string, error) {
	view, createError := patrol.parts.Volumes.Create(ctx, userID, projectID, volumeservice.CreateInput{Name: name, SizeMB: sizeMB, Shared: true})
	if createError == nil {
		return view.ID, nil
	}
	if !isStatus(createError, 409) {
		return "", createError
	}
	volumes, listError := patrol.parts.Volumes.List(ctx, userID, projectID)
	if listError != nil {
		return "", createError
	}
	if index := slices.IndexFunc(volumes, func(item volumeservice.View) bool {
		return item.Name == name && item.SizeMB == sizeMB && len(item.MountedBy) == 0
	}); index >= 0 {
		return volumes[index].ID, nil
	}
	return "", createError
}

// ensureWorkload は、ワークロードを作って、その ID を返す。同じ名前が、同じイメージですでにあれば(前の見回りが、作った後に記録できずに止まったとき)、それを引き継ぐ。
func (patrol *Patrol) ensureWorkload(ctx context.Context, link *model.Link, projectID string, setup model.Setup, mounts []runtime.Mount) (string, error) {
	spec := patrol.specContent(link, setup)
	spec.Mounts, spec.Resources = mounts, &runtime.Resources{CPUMillis: setup.CPUMillis, MemoryMiB: setup.MemoryMB}
	view, createError := patrol.parts.Workloads.Create(ctx, link.UserID, projectID, workloadservice.CreateInput{Name: setup.Name, Spec: spec, Count: max(setup.Count, 1)})
	if createError == nil {
		return view.ID, nil
	}
	if !isStatus(createError, 409) {
		return "", createError
	}
	workloads, listError := patrol.parts.Workloads.List(ctx, link.UserID, projectID)
	if listError != nil {
		return "", createError
	}
	if index := slices.IndexFunc(workloads, func(item workloadservice.View) bool {
		return item.Name == setup.Name && strings.HasPrefix(item.Image, patrol.imageRef(link.ImageName, ""))
	}); index >= 0 {
		return workloads[index].ID, nil
	}
	return "", createError
}

// ensureRoute は、公開 URL のルート(/ を、公開するポートに届ける)を作る。すでに同じ届け先のルートがあれば、作り終えたものとして扱う。
func (patrol *Patrol) ensureRoute(ctx context.Context, link *model.Link, projectID string, setup model.Setup) error {
	_, createError := patrol.parts.Routes.Create(ctx, link.UserID, projectID, routeservice.Target{Name: setup.Public.Host, Path: "/", WorkloadID: link.WorkloadID, Port: model.PublicPortName})
	if createError == nil || !isStatus(createError, 409) {
		return createError
	}
	routes, listError := patrol.parts.Routes.List(ctx, link.UserID, projectID)
	if listError != nil {
		return createError
	}
	for _, route := range routes {
		if route.Name != setup.Public.Host {
			continue
		}
		for _, path := range route.Paths {
			if path.Path == "/" && path.WorkloadID == link.WorkloadID {
				return nil
			}
		}
	}
	return createError
}
