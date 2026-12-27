package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/spec/repository"
)

// reconcileInterval は、入れ替えの途中と、遅れているものを確かめる間隔。
const reconcileInterval = 10 * time.Second

// runtime の状態のうち、入れ替えの結果の判断に使うもの。
// runtime は、あるべき状態を変えた直後は progressing を返すので、反映の前の degraded は、新しい版の失敗。
const (
	runtimeDegraded = "degraded"
	runtimeStopped  = "stopped"
)

// Run は、ctx が終わるまで、自動の入れ替えの続きを行う。途中で backend が落ちても、記録から再開できる。
func (svc *SpecService) Run(ctx context.Context) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			svc.Reconcile(ctx)
		}
	}
}

// Reconcile は、途中の入れ替えの結果を確かめ、遅れているワークロードに最新の版を適用する。
func (svc *SpecService) Reconcile(ctx context.Context) {
	states, listError := svc.store.Unsettled(ctx)
	if listError != nil {
		slog.WarnContext(ctx, "入れ替えの途中のものを読めません", "error", listError.Error())
		return
	}
	for _, state := range states {
		if settleError := svc.settle(ctx, state); settleError != nil {
			slog.WarnContext(ctx, "spec の版の入れ替えを進められません", "workload_id", state.WorkloadID, "error", settleError.Error())
		}
	}
}

// settle は、ワークロード 1 つを進める。
func (svc *SpecService) settle(ctx context.Context, state repository.State) error {
	spec, findError := svc.store.Find(ctx, state.ProjectID, state.SpecID)
	if findError != nil {
		return convert(findError)
	}
	if state.RollingVersion > 0 {
		waiting, rolledError := svc.rolled(ctx, &state, spec.Version)
		if rolledError != nil || waiting {
			return rolledError
		}
	}
	if !state.Follow || state.FailedVersion >= spec.Version {
		return nil
	}
	return svc.autoReplace(ctx, rollout{userID: state.UserID, projectID: state.ProjectID, specID: spec.ID, version: spec.Version}, state)
}

// rolled は、途中の入れ替えの結果を確かめる。結果が出たら記録して、まだ先へ進まないなら true を返す。
func (svc *SpecService) rolled(ctx context.Context, state *repository.State, latest int) (bool, error) {
	now, stateError := svc.workloads.State(ctx, state.UserID, state.ProjectID, state.WorkloadID)
	if stateError != nil {
		return true, stateError
	}
	reflected := now.ObservedSpecVersion != nil && *now.ObservedSpecVersion >= now.SpecVersion
	switch {
	case now.Status == runtimeDegraded && !reflected:
		// 最後に成功した版に戻し、失敗した版は自動では試し直さない。
		if now.ObservedSpecVersion != nil {
			if revertError := svc.workloads.Revert(ctx, state.UserID, state.ProjectID, state.WorkloadID, *now.ObservedSpecVersion); revertError != nil {
				return true, revertError
			}
		}
		state.FailedVersion, state.RollingVersion = state.RollingVersion, 0
		return true, svc.store.SetState(ctx, *state)
	case reflected || now.Status == runtimeStopped:
		state.RollingVersion = 0
		return true, svc.store.SetState(ctx, *state)
	}
	// 起動を待つ。待っている間に次の版ができたら、そちらに進む。
	return latest <= state.RollingVersion || !state.Follow, nil
}
