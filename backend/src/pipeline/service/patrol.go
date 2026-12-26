package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/pipeline/model"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// 見回りの決まり。
const (
	// patrolKey は、見回りを 1 つの backend だけが行うためのロックの番号(ジョブは 7340041)。
	patrolKey = 7340051
	// openBatch は、1 回の見回りで進める実行の数の上限。
	openBatch = 200
	// resumeAfter は、queued と starting の実行を、見回りが引き継ぐまでの時間(作っている最中の要求を、横取りしないため)。
	resumeAfter = 20 * time.Second
	// logSettle は、終わってから runtime の側を消すまでの時間(消す前に、ログの収集が追いつくように)。
	logSettle = 15 * time.Second
	// adoptWindow は、runtime の ID が分からないまま終わった実行を「残っていない」と決めるまでの時間(作る要求が、まだ処理中のことがあるため)。
	adoptWindow = 2 * time.Minute
)

// Run は、見回りを一定の間隔で動かす。ctx が終わるまで戻らない。
func (svc *PipelineService) Run(ctx context.Context, interval time.Duration) {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if patrolError := svc.Patrol(ctx); patrolError != nil {
				slog.WarnContext(ctx, "パイプラインの見回りに失敗しました", "error", patrolError.Error())
			}
			timer.Reset(interval)
		}
	}
}

// Patrol は、見回りを 1 回行う: 始める途中の実行を進め、動いている実行の結果を取り、終わった実行の runtime の側を消す。
func (svc *PipelineService) Patrol(ctx context.Context) error {
	return svc.store.RunExclusive(ctx, patrolKey, func(ctx context.Context) error {
		runs, openError := svc.store.Open(ctx, svc.clock().Add(-resumeAfter), openBatch)
		if openError != nil {
			return openError
		}
		for _, run := range runs {
			svc.resume(ctx, run)
		}
		return nil
	})
}

// resume は、実行 1 つを、今の状態から先へ進める。失敗は、ログに残して次の回に任せる。
func (svc *PipelineService) resume(ctx context.Context, run model.Run) {
	project, lookupError := svc.lookup.FindByID(ctx, run.ProjectID)
	if lookupError != nil || project.Status == projectmodel.StatusDeleting || project.TenantID == "" {
		// プロジェクトが消えているか、消している途中。runtime の側は Tenant ごと消える。
		return
	}
	switch run.State {
	case model.RunQueued, model.RunStarting:
		svc.resumeStart(ctx, project, run)
	case model.RunRunning:
		if current := svc.refresh(ctx, run); current.Finished() {
			svc.cleanup(ctx, project, current)
		}
	default:
		svc.cleanup(ctx, project, run)
	}
}

// resumeStart は、始める途中の実行を進める(落ちた後の続きや、通信の失敗のやり直し)。
func (svc *PipelineService) resumeStart(ctx context.Context, project projectmodel.Project, run model.Run) {
	if svc.clock().Sub(run.CreatedAt) > startGiveUp {
		svc.fail(ctx, run, "動かし始められないまま、時間が経ちました", false)
		return
	}
	if run.State == model.RunQueued {
		if reserveError := svc.reserve(ctx, run); reserveError != nil {
			svc.fail(ctx, run, reasonOf(reserveError), true)
			return
		}
		run = svc.reload(ctx, run)
	}
	svc.launch(ctx, project, run)
}

// cleanup は、結果を記録し終えた実行の、runtime のパイプラインを消し、古い記録を捨てる。やり直せる。
func (svc *PipelineService) cleanup(ctx context.Context, project projectmodel.Project, run model.Run) {
	if run.Cleaned {
		return
	}
	waited := svc.clock().Sub(run.FinishedAt)
	// 中止は、すぐに止めるので待たない。
	if run.State != model.RunCancelled && run.RuntimePipelineID != "" && waited < logSettle {
		return
	}
	if run.RuntimePipelineID == "" && waited < adoptWindow {
		return
	}
	if removeError := svc.removeRuntime(ctx, project.TenantID, run); removeError != nil {
		slog.WarnContext(ctx, "runtime のパイプラインを消せませんでした", "run_id", run.ID, "error", removeError.Error())
		_ = svc.store.Touch(ctx, run.ID) // 消せないものが、他の実行の番を奪い続けないように後ろに回す
		return
	}
	if markError := svc.store.MarkCleaned(ctx, run.ID); markError != nil {
		slog.WarnContext(ctx, "実行を片付け済みにできませんでした", "run_id", run.ID, "error", markError.Error())
		return
	}
	if pruneError := svc.store.Prune(ctx, run.PipelineID, model.KeepRuns); pruneError != nil {
		slog.WarnContext(ctx, "古い実行を消せませんでした", "pipeline_id", run.PipelineID, "error", pruneError.Error())
	}
}

// removeRuntime は、実行の runtime のパイプラインを消す。ID が分からなければ名前から探す。無ければ何もしない。
func (svc *PipelineService) removeRuntime(ctx context.Context, tenantID string, run model.Run) error {
	runtimeID := run.RuntimePipelineID
	if runtimeID == "" {
		found, findError := svc.findRuntimeByName(ctx, tenantID, run.RuntimeName())
		if findError != nil {
			return findError
		}
		if found == nil {
			return nil
		}
		runtimeID = found.ID
	}
	if deleteError := svc.runtime.DeletePipeline(ctx, runtimeID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		return deleteError
	}
	return nil
}
