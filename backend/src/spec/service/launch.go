package service

import (
	"context"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/model"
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

// Apply は、今あるワークロードを、この spec の今の版にする(大きさと台数は、そのまま)。
func (svc *SpecService) Apply(ctx context.Context, userID string, projectID string, specID string, workloadID string) (workloadservice.View, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return workloadservice.View{}, loadError
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return workloadservice.View{}, openError
	}
	return svc.replace(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: spec.Version, template: content}, workloadID)
}

// rollout は、ワークロードに反映する spec の版。
type rollout struct {
	// userID と projectID は、持ち主。
	userID    string
	projectID string
	// specID と version と template は、反映する spec と版と中身。
	specID   string
	version  int
	template runtime.SpecInput
}

// replace は、ワークロードの中身を、ひな形に入れ替えて、結び付けを記録する。
func (svc *SpecService) replace(ctx context.Context, next rollout, workloadID string) (workloadservice.View, error) {
	view, mutateError := svc.workloads.Mutate(ctx, next.userID, next.projectID, workloadID, func(current *runtime.SpecInput) error {
		*current = model.Overlay(next.template, *current)
		return nil
	})
	if mutateError != nil {
		return workloadservice.View{}, mutateError
	}
	if linkError := svc.store.Link(ctx, workloadID, next.specID, next.version, view.SpecVersion); linkError != nil {
		return workloadservice.View{}, apperror.Internal(linkError)
	}
	return view, nil
}

// UpdateResult は、spec を直した結果。
type UpdateResult struct {
	// Spec は、直した後の spec。
	Spec View `json:"spec"`
	// Failed は、新しい版に入れ替えられなかったワークロードの名前。
	Failed []string `json:"failed"`
}

// Update は、変えた項目だけを当てた新しい版を作り、自動で入れ替えるワークロードに反映する。
func (svc *SpecService) Update(ctx context.Context, userID string, projectID string, specID string, change func(content *runtime.SpecInput) error) (UpdateResult, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return UpdateResult{}, loadError
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return UpdateResult{}, openError
	}
	if changeError := change(&content); changeError != nil {
		return UpdateResult{}, apperror.InvalidRequest(changeError.Error())
	}
	sealed, template, sealError := svc.seal(content)
	if sealError != nil {
		return UpdateResult{}, sealError
	}
	version, addError := svc.store.AddVersion(ctx, spec.ID, template.Image, sealed)
	if addError != nil {
		return UpdateResult{}, convert(addError)
	}
	failed, propagateError := svc.propagate(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: version, template: template})
	if propagateError != nil {
		return UpdateResult{}, propagateError
	}
	view, getError := svc.Get(ctx, userID, projectID, spec.ID)
	return UpdateResult{Spec: view, Failed: failed}, getError
}

// propagate は、この spec を使っていて、自動で入れ替えるワークロードを、新しい版にする。入れ替えられなかった名前を返す。
func (svc *SpecService) propagate(ctx context.Context, next rollout) ([]string, error) {
	users, usersError := svc.store.Users(ctx, next.projectID)
	if usersError != nil {
		return nil, apperror.Internal(usersError)
	}
	failed := []string{}
	for _, user := range users {
		if user.SpecID != next.specID || !user.Follow {
			continue
		}
		// 1 つが入れ替えられなくても、残りは続ける。
		if _, replaceError := svc.replace(ctx, next, user.WorkloadID); replaceError != nil {
			slog.WarnContext(ctx, "spec の新しい版に入れ替えられません", "workload_id", user.WorkloadID, "error", replaceError.Error())
			failed = append(failed, user.Name)
		}
	}
	return failed, nil
}
