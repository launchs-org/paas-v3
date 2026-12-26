package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/job/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// 実行の扱いの時間。
const (
	// startGiveUp は、runtime に作れないまま、これだけ経ったら、あきらめて失敗にする。
	startGiveUp = 10 * time.Minute
	// listLimit は、実行の一覧で返す件数。
	listLimit = model.KeepRuns + 30
)

// errChanged は、上限を確保しようとしたとき、実行がすでに別の状態になっていた(止められたなど)ときのエラー。
var errChanged = errors.New("実行の状態が変わっていました")

// newRun は、ジョブの実行の記録(queued)を作る。
func newRun(job model.Job, trigger string, scheduledFor time.Time, now time.Time) model.Run {
	return model.Run{ID: ids.New(), JobID: job.ID, ProjectID: job.ProjectID, UserID: job.UserID, JobName: job.Name, SpecName: job.SpecName,
		Command: job.Command, Trigger: trigger, ScheduledFor: scheduledFor, State: model.RunQueued, CreatedAt: now, UpdatedAt: now}
}

// RunNow は、ジョブを今すぐ 1 回動かす。予定の時刻は変えない。前の回が動いていれば 409。
func (svc *JobService) RunNow(ctx context.Context, userID string, projectID string, jobID string) (RunView, error) {
	project, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return RunView{}, findError
	}
	run := newRun(job, model.TriggerManual, time.Time{}, svc.clock())
	if insertError := svc.store.InsertManual(ctx, run); insertError != nil {
		return RunView{}, convert(insertError)
	}
	started, beginError := svc.begin(ctx, project, run, job, true)
	if beginError != nil {
		return RunView{}, beginError
	}
	return RunViewOf(started), nil
}

// begin は、記録した実行を動かし始める: Spec を写し、上限を確保し、runtime に job を作る。
// 動かせないと分かったとき、「今すぐ実行」(manual)は、記録を消してエラーを返す。予定の回は、失敗として記録に残す(利用者が気づけるように)。
func (svc *JobService) begin(ctx context.Context, project projectmodel.Project, run model.Run, job model.Job, manual bool) (model.Run, error) {
	spec, prepareError := svc.prepare(ctx, project, run, job)
	if errors.Is(prepareError, errChanged) {
		return svc.reload(ctx, run), nil
	}
	if prepareError != nil {
		return svc.abandon(ctx, run, prepareError, manual)
	}
	return svc.launch(ctx, project, run, spec), nil
}

// prepare は、Spec を作り、まだなら上限を確保する(CPU とメモリを、利用者の上限に数え始める)。
func (svc *JobService) prepare(ctx context.Context, project projectmodel.Project, run model.Run, job model.Job) (runtime.SpecInput, error) {
	spec, specError := svc.buildSpec(ctx, project, job.WithCommand(run.Command))
	if specError != nil {
		return runtime.SpecInput{}, specError
	}
	if run.State != model.RunQueued {
		return spec, nil
	}
	if reserveError := svc.reserve(ctx, run, spec); reserveError != nil {
		return runtime.SpecInput{}, reserveError
	}
	return spec, nil
}

// reserve は、利用者の上限の行をロックして、この実行の CPU とメモリが収まるかを確かめ、収まれば starting にして確保する。
// ロックの中で starting にする(別の接続で書く)ので、同時に始まる他の実行は、この分を数えた上で確かめる。
func (svc *JobService) reserve(ctx context.Context, run model.Run, spec runtime.SpecInput) error {
	footprint := quotamodel.Footprint{CPUMillis: spec.Resources.CPUMillis, MemoryMB: spec.Resources.MemoryMiB, Count: 1}
	lockError := svc.gate.WithLock(ctx, run.UserID, func(ledger quotamodel.Ledger) error {
		if checkError := ledger.Limits().CheckShape(ledger.Usage(), quotamodel.Footprint{}, footprint); checkError != nil {
			return checkError
		}
		changed, markError := svc.store.MarkStarting(ctx, run.ID, footprint.CPUMillis, footprint.MemoryMB)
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

// abandon は、動かせなかった実行の後始末をする。
func (svc *JobService) abandon(ctx context.Context, run model.Run, cause error, manual bool) (model.Run, error) {
	if manual {
		if deleteError := svc.store.DeleteQueued(ctx, run.ID); deleteError != nil {
			slog.WarnContext(ctx, "動かせなかった実行の記録を消せませんでした", "run_id", run.ID, "error", deleteError.Error())
		}
		if _, ok := apperror.As(cause); ok {
			return model.Run{}, cause
		}
		return model.Run{}, apperror.Internal(cause)
	}
	svc.fail(ctx, run, reasonOf(cause), false)
	return svc.reload(ctx, run), nil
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

// fail は、実行を失敗にする。runtime に job を作ったかもしれないときは(maybeCreated)、片付けを残して、見回りが名前から探して消す。
func (svc *JobService) fail(ctx context.Context, run model.Run, reason string, maybeCreated bool) {
	result := repository.Result{State: model.RunFailed, Reason: reason, FinishedAt: svc.clock(), Cleaned: !maybeCreated}
	if _, finishError := svc.store.Finish(ctx, run.ID, result); finishError != nil {
		slog.WarnContext(ctx, "実行を失敗にできませんでした", "run_id", run.ID, "error", finishError.Error())
	}
}

// reload は、実行を読み直す(読めなければ、今の値を返す)。
func (svc *JobService) reload(ctx context.Context, run model.Run) model.Run {
	reloaded, findError := svc.store.FindRun(ctx, run.JobID, run.ID)
	if findError != nil {
		return run
	}
	return reloaded
}

// launch は、runtime に job を作って、running にする。作れなければ、続けられない誤りは失敗にし、通信の失敗などは見回りに任せる(名前が決まっているので、やり直しても二重にならない)。
func (svc *JobService) launch(ctx context.Context, project projectmodel.Project, run model.Run, spec runtime.SpecInput) model.Run {
	workload, createError := svc.createOrAdopt(ctx, project.TenantID, run, spec)
	if createError != nil {
		svc.launchFailed(ctx, run, createError)
		return svc.reload(ctx, run)
	}
	changed, markError := svc.store.MarkRunning(ctx, run.ID, workload.ID)
	if markError != nil {
		slog.WarnContext(ctx, "実行を running にできませんでした。見回りが続けます", "run_id", run.ID, "error", markError.Error())
		return svc.reload(ctx, run)
	}
	if !changed {
		// 作っている間に、止められた(または別の backend が先に進めた)。止められたなら、作ったものを消す。
		if current := svc.reload(ctx, run); current.State != model.RunRunning {
			svc.deleteQuietly(ctx, workload.ID)
		}
	}
	return svc.reload(ctx, run)
}

// deleteQuietly は、runtime の job を消す(失敗は、見回りが名前から探して消し直す)。
func (svc *JobService) deleteQuietly(ctx context.Context, workloadID string) {
	if deleteError := svc.runtime.DeleteWorkload(ctx, workloadID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		slog.WarnContext(ctx, "runtime の job を消せませんでした", "spec_id", workloadID, "error", deleteError.Error())
	}
}

// createOrAdopt は、runtime に job を作る。同じ名前がすでにあれば(前の試みで作った後に落ちた)、それを使う。
func (svc *JobService) createOrAdopt(ctx context.Context, tenantID string, run model.Run, spec runtime.SpecInput) (runtime.Workload, error) {
	svc.registry.Attach(run.ProjectID, &spec)
	request := runtime.CreateWorkloadRequest{Name: model.RuntimeName(run.ID), Type: "job", Spec: spec}
	workload, createError := svc.runtime.CreateWorkload(ctx, tenantID, request)
	var runtimeError *runtime.Error
	if errors.As(createError, &runtimeError) && runtimeError.Status == 409 && runtimeError.Code == "name_taken" {
		found, foundError := svc.findRuntimeByName(ctx, tenantID, request.Name)
		if foundError != nil {
			return runtime.Workload{}, foundError
		}
		if found != nil {
			return *found, nil
		}
	}
	return workload, createError
}

// findRuntimeByName は、Tenant の中の runtime の job を名前で探す(無ければ nil)。
func (svc *JobService) findRuntimeByName(ctx context.Context, tenantID string, name string) (*runtime.Workload, error) {
	workloads, listError := svc.runtime.ListWorkloads(ctx, tenantID)
	if listError != nil {
		return nil, listError
	}
	for index := range workloads {
		if workloads[index].Name == name {
			return &workloads[index], nil
		}
	}
	return nil, nil //nolint:nilnil // 無いことは、エラーではない
}

// launchFailed は、runtime に作れなかったときの扱いを決める。
// 入力の誤り、イメージが無い、上限など、待っても直らないもの(400、404、409)は失敗にする。通信の失敗などは、見回りがやり直す。ただし、長く続けば、あきらめる。
func (svc *JobService) launchFailed(ctx context.Context, run model.Run, createError error) {
	var runtimeError *runtime.Error
	permanent := errors.As(createError, &runtimeError) && (runtimeError.Status == 400 || runtimeError.Status == 404 || runtimeError.Status == 409)
	switch {
	case permanent:
		svc.fail(ctx, run, reasonOf(createError), false)
	case svc.clock().Sub(run.CreatedAt) > startGiveUp:
		svc.fail(ctx, run, "基盤につながらず、動かせませんでした", true)
	default:
		slog.WarnContext(ctx, "runtime に job を作れませんでした。見回りがやり直します", "run_id", run.ID, "error", createError.Error())
		_ = svc.store.Touch(ctx, run.ID) // 記録できなくても、次の見回りで同じことが起きるだけ
	}
}

// Cancel は、動いている(動かし始める)実行を止める。runtime の job を消し、ログは後で写す。
func (svc *JobService) Cancel(ctx context.Context, userID string, projectID string, jobID string, runID string) (RunView, error) {
	project, run, findError := svc.findRun(ctx, userID, projectID, jobID, runID)
	if findError != nil {
		return RunView{}, findError
	}
	if run.Finished() {
		return RunView{}, apperror.Conflict("run_finished", "この実行はすでに完了しています")
	}
	if run.RuntimeWorkloadID != "" {
		if deleteError := svc.runtime.DeleteWorkload(ctx, run.RuntimeWorkloadID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
			return RunView{}, runtime.ToAppError(deleteError)
		}
	}
	result := repository.Result{State: model.RunCancelled, Reason: "止めました", FinishedAt: svc.clock(), RuntimeWorkloadID: run.RuntimeWorkloadID}
	if _, finishError := svc.store.Finish(ctx, run.ID, result); finishError != nil {
		return RunView{}, convert(finishError)
	}
	slog.InfoContext(ctx, "ジョブの実行を止めました", "run_id", run.ID, "project_id", project.ID)
	return RunViewOf(svc.reload(ctx, run)), nil
}

// findRun は、ジョブの中の実行を探す。他人のものは 404。
func (svc *JobService) findRun(ctx context.Context, userID string, projectID string, jobID string, runID string) (projectmodel.Project, model.Run, error) {
	project, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return projectmodel.Project{}, model.Run{}, findError
	}
	run, runError := svc.store.FindRun(ctx, job.ID, runID)
	if runError != nil {
		return projectmodel.Project{}, model.Run{}, convert(runError)
	}
	return project, run, nil
}

// GetRun は、実行を返す。動いていれば、runtime で今の様子を確かめてから返す。
func (svc *JobService) GetRun(ctx context.Context, userID string, projectID string, jobID string, runID string) (RunView, error) {
	_, run, findError := svc.findRun(ctx, userID, projectID, jobID, runID)
	if findError != nil {
		return RunView{}, findError
	}
	return RunViewOf(svc.refresh(ctx, run)), nil
}

// ListRuns は、ジョブの実行を新しい順に返す。
func (svc *JobService) ListRuns(ctx context.Context, userID string, projectID string, jobID string) ([]RunView, error) {
	_, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return nil, findError
	}
	runs, listError := svc.store.ListRuns(ctx, job.ID, listLimit)
	if listError != nil {
		return nil, convert(listError)
	}
	return svc.viewsOf(ctx, runs), nil
}

// ListProjectRuns は、プロジェクトの全部のジョブの実行を新しい順に返す(「実行の記録」の表)。
func (svc *JobService) ListProjectRuns(ctx context.Context, userID string, projectID string) ([]RunView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	runs, listError := svc.store.ListProjectRuns(ctx, project.ID, listLimit)
	if listError != nil {
		return nil, convert(listError)
	}
	return svc.viewsOf(ctx, runs), nil
}

// viewsOf は、実行を応答の形にする(動いているものは、先に様子を確かめる)。
func (svc *JobService) viewsOf(ctx context.Context, runs []model.Run) []RunView {
	views := make([]RunView, 0, len(runs))
	for _, run := range runs {
		views = append(views, RunViewOf(svc.refresh(ctx, run)))
	}
	return views
}

// refresh は、動いている実行の様子を runtime で確かめて、終わっていれば結果を記録する。確かめられなければ、今の値を返す。
func (svc *JobService) refresh(ctx context.Context, run model.Run) model.Run {
	if run.State != model.RunRunning {
		return run
	}
	if observeError := svc.observe(ctx, run); observeError != nil {
		slog.WarnContext(ctx, "実行の様子を確かめられませんでした", "run_id", run.ID, "error", observeError.Error())
		return run
	}
	return svc.reload(ctx, run)
}
