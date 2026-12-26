package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/pipeline/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// 実行の扱いの時間と数。
const (
	// startGiveUp は、runtime に作れないまま、これだけ経ったら、あきらめて失敗にする。
	startGiveUp = 10 * time.Minute
	// listLimit は、実行の一覧で返す件数。
	listLimit = model.KeepRuns + 30
)

// errChanged は、上限を確保しようとしたとき、実行がすでに別の状態になっていた(中止されたなど)ときのエラー。
var errChanged = errors.New("実行の状態が変わっていました")

// Start は、定義を今すぐ 1 回実行する。前の回が動いていれば 409。
func (svc *PipelineService) Start(ctx context.Context, userID string, projectID string, pipelineID string) (RunView, error) {
	project, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return RunView{}, findError
	}
	plan, planError := svc.plan(ctx, pipeline)
	if planError != nil {
		return RunView{}, planError
	}
	sealed, sealError := svc.seal(plan.Request)
	if sealError != nil {
		return RunView{}, sealError
	}
	run := model.Run{ID: ids.New(), PipelineID: pipeline.ID, ProjectID: project.ID, UserID: userID, PipelineName: pipeline.Name, State: model.RunQueued,
		CPUMillis: plan.CPUMillis, MemoryMB: plan.MemoryMB, WorkspaceMB: plan.WorkspaceMB, CreatedAt: svc.clock(), Steps: plan.Steps}
	inserted, insertError := svc.store.InsertRun(ctx, run, sealed)
	if insertError != nil {
		return RunView{}, convert(insertError)
	}
	if reserveError := svc.reserve(ctx, inserted); reserveError != nil && !errors.Is(reserveError, errChanged) {
		// 上限を超えるなど、始められないと分かった回は、記録に残さない(理由は、この応答で伝える)。
		if deleteError := svc.store.DeleteQueued(ctx, inserted.ID); deleteError != nil {
			slog.WarnContext(ctx, "始められなかった実行の記録を消せませんでした", "run_id", inserted.ID, "error", deleteError.Error())
		}
		return RunView{}, convert(reserveError)
	}
	return RunViewOf(svc.launch(ctx, project, svc.reload(ctx, inserted))), nil
}

// seal は、runtime に送る内容を、秘密の値を含むので暗号化する。
func (svc *PipelineService) seal(request runtime.CreatePipelineRequest) ([]byte, error) {
	plain, marshalError := json.Marshal(request)
	if marshalError != nil {
		return nil, apperror.Internal(marshalError)
	}
	sealed, sealError := svc.box.Seal(plain)
	if sealError != nil {
		return nil, apperror.Internal(sealError)
	}
	return sealed, nil
}

// reserve は、利用者の上限の行をロックして、この実行の CPU、メモリ、作業用の領域が収まるかを確かめ、収まれば starting にして確保する。
// ロックの中で starting にする(別の接続で書く)ので、同時に始まる他の実行は、この分を数えた上で確かめる。
func (svc *PipelineService) reserve(ctx context.Context, run model.Run) error {
	footprint := quotamodel.Footprint{CPUMillis: run.CPUMillis, MemoryMB: run.MemoryMB, Count: 1}
	lockError := svc.gate.WithLock(ctx, run.UserID, func(ledger quotamodel.Ledger) error {
		if checkError := ledger.Limits().CheckShape(ledger.Usage(), quotamodel.Footprint{}, footprint); checkError != nil {
			return checkError
		}
		if run.WorkspaceMB > 0 {
			if checkError := ledger.Limits().CheckResize(ledger.Usage(), 0, run.WorkspaceMB); checkError != nil {
				return checkError
			}
		}
		changed, markError := svc.store.MarkStarting(ctx, run.ID)
		if markError != nil {
			return markError
		}
		if !changed {
			return errChanged
		}
		return nil
	})
	if errors.Is(lockError, errChanged) {
		return errChanged
	}
	return quotaservice.ToConflict(lockError)
}

// launch は、starting の実行を runtime に作って、running にする。作れなければ、直らない誤りは失敗にし、通信の失敗などは見回りに任せる
// (名前が決まっているので、やり直しても二重にならない)。
func (svc *PipelineService) launch(ctx context.Context, project projectmodel.Project, run model.Run) model.Run {
	if run.State != model.RunStarting {
		return run
	}
	pipeline, createError := svc.createOrAdopt(ctx, project.TenantID, run)
	if createError != nil {
		svc.launchFailed(ctx, run, createError)
		return svc.reload(ctx, run)
	}
	next := observed(run, pipeline, svc.clock())
	recorded, recordError := svc.store.Record(ctx, next, []string{model.RunStarting})
	if recordError != nil {
		slog.WarnContext(ctx, "実行を running にできませんでした。見回りが続けます", "run_id", run.ID, "error", recordError.Error())
		return svc.reload(ctx, run)
	}
	if !recorded {
		// 作っている間に、中止された(または別の backend が先に進めた)。終わっているか、定義ごと記録が消えていれば、作ったものを消す
		// (記録が無いと、見回りは消せない)。
		current, findError := svc.store.FindRun(ctx, run.PipelineID, run.ID)
		if errors.Is(findError, repository.ErrNotFound) || (findError == nil && current.Finished()) {
			if deleteError := svc.runtime.DeletePipeline(ctx, pipeline.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
				slog.WarnContext(ctx, "runtime のパイプラインを消せませんでした", "run_id", run.ID, "error", deleteError.Error())
			}
		}
	}
	return svc.reload(ctx, run)
}

// createOrAdopt は、runtime にパイプラインを作る。同じ名前がすでにあれば(前の試みで作った後に落ちた)、それを使う。
// 回の番号は使い回さないので、同じ名前は、この回のものだけになる。
func (svc *PipelineService) createOrAdopt(ctx context.Context, tenantID string, run model.Run) (runtime.Pipeline, error) {
	sealed, loadError := svc.store.Request(ctx, run.ID)
	if loadError != nil {
		return runtime.Pipeline{}, loadError
	}
	plain, openError := svc.box.Open(sealed)
	if openError != nil {
		return runtime.Pipeline{}, apperror.Conflict("spec_unreadable", "保存した設定を読めませんでした。もう一度実行してください")
	}
	var request runtime.CreatePipelineRequest
	if unmarshalError := json.Unmarshal(plain, &request); unmarshalError != nil {
		return runtime.Pipeline{}, apperror.Internal(unmarshalError)
	}
	request.Name = run.RuntimeName()
	pipeline, createError := svc.runtime.CreatePipeline(ctx, tenantID, request)
	if runtime.IsStatus(createError, 409) {
		found, findError := svc.findRuntimeByName(ctx, tenantID, request.Name)
		if findError != nil {
			return runtime.Pipeline{}, findError
		}
		if found != nil && found.Status != "deleting" {
			return *found, nil
		}
	}
	return pipeline, createError
}

// findRuntimeByName は、Tenant の中の runtime のパイプラインを名前で探す(無ければ nil)。
func (svc *PipelineService) findRuntimeByName(ctx context.Context, tenantID string, name string) (*runtime.Pipeline, error) {
	pipelines, listError := svc.runtime.ListPipelines(ctx, tenantID)
	if listError != nil {
		return nil, listError
	}
	for index := range pipelines {
		if pipelines[index].Name == name {
			return &pipelines[index], nil
		}
	}
	return nil, nil //nolint:nilnil // 無いことは、エラーではない
}

// launchFailed は、runtime に作れなかったときの扱いを決める。待っても直らないもの(400、404、409 など)は失敗にする。
// 通信の失敗などは、見回りがやり直す。ただし、長く続けば、あきらめる。
func (svc *PipelineService) launchFailed(ctx context.Context, run model.Run, createError error) {
	var runtimeError *runtime.Error
	permanent := errors.As(createError, &runtimeError) && (runtimeError.Status == 400 || runtimeError.Status == 404 || runtimeError.Status == 409)
	_, unusable := apperror.As(createError)
	switch {
	case permanent || unusable:
		svc.fail(ctx, run, reasonOf(createError), true)
	case svc.clock().Sub(run.CreatedAt) > startGiveUp:
		svc.fail(ctx, run, "基盤につながらず、動かせませんでした", false)
	default:
		slog.WarnContext(ctx, "runtime にパイプラインを作れませんでした。見回りがやり直します", "run_id", run.ID, "error", createError.Error())
		_ = svc.store.Touch(ctx, run.ID) // 記録できなくても、次の見回りで同じことが起きるだけ
	}
}

// reasonOf は、利用者に見せる失敗の理由の文を返す(秘密の値を含みうる内部のエラーの文は使わない)。
func reasonOf(err error) string {
	if apiError, ok := apperror.As(err); ok {
		return apiError.Message
	}
	var runtimeError *runtime.Error
	if errors.As(err, &runtimeError) && runtimeError.Message != "" {
		return runtimeError.Message
	}
	return "動かせませんでした"
}

// fail は、始められなかった実行を失敗にする。nothingCreated でなければ、runtime に作ったかもしれないので、片付けを残して見回りが名前から探して消す。
func (svc *PipelineService) fail(ctx context.Context, run model.Run, reason string, nothingCreated bool) {
	now := svc.clock()
	next := run
	next.State, next.Reason, next.FinishedAt, next.Cleaned, next.Steps = model.RunFailed, reason, now, nothingCreated, run.FailedSteps(now)
	if _, recordError := svc.store.Record(ctx, next, []string{model.RunQueued, model.RunStarting}); recordError != nil {
		slog.WarnContext(ctx, "実行を失敗にできませんでした", "run_id", run.ID, "error", recordError.Error())
	}
}

// reload は、実行を読み直す(読めなければ、今の値を返す)。
func (svc *PipelineService) reload(ctx context.Context, run model.Run) model.Run {
	reloaded, findError := svc.store.FindRun(ctx, run.PipelineID, run.ID)
	if findError != nil {
		return run
	}
	return reloaded
}

// findRun は、定義の中の実行を探す。他人のものは 404。
func (svc *PipelineService) findRun(ctx context.Context, userID string, projectID string, pipelineID string, runID string) (projectmodel.Project, model.Run, error) {
	project, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return projectmodel.Project{}, model.Run{}, findError
	}
	run, runError := svc.store.FindRun(ctx, pipeline.ID, runID)
	if runError != nil {
		return projectmodel.Project{}, model.Run{}, convert(runError)
	}
	return project, run, nil
}

// GetRun は、実行を返す。動いていれば、runtime で今の様子を確かめてから返す。
func (svc *PipelineService) GetRun(ctx context.Context, userID string, projectID string, pipelineID string, runID string) (RunView, error) {
	_, run, findError := svc.findRun(ctx, userID, projectID, pipelineID, runID)
	if findError != nil {
		return RunView{}, findError
	}
	return RunViewOf(svc.refresh(ctx, run)), nil
}

// ListRuns は、定義の実行を新しい順に返す。
func (svc *PipelineService) ListRuns(ctx context.Context, userID string, projectID string, pipelineID string) ([]RunView, error) {
	_, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return nil, findError
	}
	runs, listError := svc.store.ListRuns(ctx, pipeline.ID, listLimit)
	if listError != nil {
		return nil, convert(listError)
	}
	views := make([]RunView, 0, len(runs))
	for _, run := range runs {
		views = append(views, RunViewOf(svc.refresh(ctx, run)))
	}
	return views, nil
}

// Cancel は、動いている実行を中止する。そこまでの結果を記録してから、runtime のパイプラインを消す(消すと中止になる)。
func (svc *PipelineService) Cancel(ctx context.Context, userID string, projectID string, pipelineID string, runID string) (RunView, error) {
	project, run, findError := svc.findRun(ctx, userID, projectID, pipelineID, runID)
	if findError != nil {
		return RunView{}, findError
	}
	run = svc.refresh(ctx, run)
	if run.Finished() {
		return RunView{}, apperror.Conflict("run_finished", "この実行はすでに完了しています")
	}
	now := svc.clock()
	next := run
	next.State, next.Reason, next.FinishedAt, next.Cleaned, next.Steps = model.RunCancelled, "中止しました", now, false, run.CancelledSteps(now)
	recorded, recordError := svc.store.Record(ctx, next, []string{run.State})
	if recordError != nil {
		return RunView{}, convert(recordError)
	}
	if !recorded {
		return RunView{}, apperror.Conflict("run_changed", "実行の状態が変わりました。もう一度試してください")
	}
	// すぐに消して止める。失敗しても、見回りが消し直す。
	if next.RuntimePipelineID != "" {
		if removeError := svc.removeRuntime(ctx, project.TenantID, next); removeError != nil {
			slog.WarnContext(ctx, "runtime のパイプラインを消せませんでした。見回りが続けます", "run_id", run.ID, "error", removeError.Error())
		} else if markError := svc.store.MarkCleaned(ctx, run.ID); markError != nil {
			return RunView{}, convert(markError)
		}
	}
	slog.InfoContext(ctx, "パイプラインの実行を中止しました", "run_id", run.ID, "project_id", project.ID)
	return RunViewOf(svc.reload(ctx, run)), nil
}
