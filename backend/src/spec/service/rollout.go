package service

import (
	"context"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// rollout は、ワークロードに反映する spec の版。
type rollout struct {
	// userID と projectID は、持ち主。
	userID    string
	projectID string
	// specID と version は、反映する spec と版。change は、今の中身に当てる変更。
	specID  string
	version int
	change  func(current *runtime.SpecInput) error
}

// replace は、ワークロードに変更を当てて、結び付けを記録する。
func (svc *SpecService) replace(ctx context.Context, next rollout, workloadID string) (workloadservice.View, error) {
	view, mutateError := svc.workloads.Mutate(ctx, next.userID, next.projectID, workloadID, next.change)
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

// Update は、変えた項目だけを当てた新しい版を作り、自動で入れ替えるワークロードに、同じ変更を反映する。
// 中身を丸ごと置き換えないのは、ワークロードごとに足したもの(サービスのポートなど)を消さないため。
func (svc *SpecService) Update(ctx context.Context, userID string, projectID string, specID string, change func(content *runtime.SpecInput) error) (UpdateResult, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return UpdateResult{}, loadError
	}
	version, saveError := svc.addVersion(ctx, spec, change)
	if saveError != nil {
		return UpdateResult{}, saveError
	}
	failed, propagateError := svc.propagate(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: version, change: change})
	if propagateError != nil {
		return UpdateResult{}, propagateError
	}
	view, getError := svc.Get(ctx, userID, projectID, spec.ID)
	return UpdateResult{Spec: view, Failed: failed}, getError
}

// propagate は、この spec を使っていて、自動で入れ替えるワークロードに、変更を当てる。当てられなかった名前を返す。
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
