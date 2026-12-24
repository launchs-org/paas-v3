package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/job/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// 見回りの決まり。
const (
	// patrolKey は、見回りを 1 つの backend だけが行うためのロックの番号。ほかの見回り(GitHub 連携は 7340031)と重ねない。
	// 重なると、片方が動いている間、もう片方が止まり、時刻どおりに動かなくなるため。
	patrolKey = 7340041
	// dueBatch と openBatch は、1 回の見回りで進める、ジョブと実行の数の上限。
	dueBatch  = 50
	openBatch = 200
	// resumeAfter は、queued と starting の実行を、見回りが引き継ぐまでの時間(作っている最中の要求を、横取りしないため)。
	resumeAfter = 20 * time.Second
	// logSettle は、終わってから、ログを写し始めるまでの時間(ログの収集に少し遅れがあるため)。
	logSettle = 15 * time.Second
	// logGiveUp は、ログを写せないまま、これだけ経ったら、あきらめて runtime の job を消す(迷子を残さないため)。
	logGiveUp = 10 * time.Minute
)

// Run は、見回りを一定の間隔で動かす。ctx が終わるまで戻らない。
func (svc *JobService) Run(ctx context.Context, interval time.Duration) {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if patrolError := svc.Patrol(ctx); patrolError != nil {
				slog.WarnContext(ctx, "ジョブの見回りに失敗しました", "error", patrolError.Error())
			}
			timer.Reset(interval)
		}
	}
}

// Patrol は、見回りを 1 回行う: 時刻が来たジョブの実行を作り、動いている実行の結果を取り、終わった実行のログを写して runtime の job を消す。
// 他の backend が同時に動かさない(アドバイザリロック)。
func (svc *JobService) Patrol(ctx context.Context) error {
	return svc.store.RunExclusive(ctx, patrolKey, func(ctx context.Context) error {
		svc.claimDue(ctx)
		svc.advanceOpen(ctx)
		return nil
	})
}

// claimDue は、時刻が来たジョブを取って、実行を作り、動かし始める。
func (svc *JobService) claimDue(ctx context.Context) {
	now := svc.clock()
	jobs, dueError := svc.store.Due(ctx, now, dueBatch)
	if dueError != nil {
		slog.WarnContext(ctx, "時刻が来たジョブを読めませんでした", "error", dueError.Error())
		return
	}
	for _, job := range jobs {
		svc.claimOne(ctx, job, now)
	}
}

// claimOne は、時刻が来たジョブ 1 つを取る。次の時刻へ進めて、この回の記録を足すのは、1 つのトランザクション。
// 同じ回は、(job_id, scheduled_for) の一意の制約と、次の時刻の条件つきの更新で、1 つの backend しか取れない。
func (svc *JobService) claimOne(ctx context.Context, job model.Job, now time.Time) {
	plan := job.PlanDue(job.NextRunAt, now)
	run := newRun(job, model.TriggerSchedule, job.NextRunAt, now)
	if !plan.Run {
		run.State, run.Reason = model.RunSkipped, plan.SkipReason
	}
	recorded, claimed, advanceError := svc.store.Advance(ctx, job.ID, job.NextRunAt, plan.Next, run)
	if advanceError != nil {
		slog.WarnContext(ctx, "ジョブの回を記録できませんでした", "job_id", job.ID, "error", advanceError.Error())
		return
	}
	if !claimed {
		return
	}
	if recorded.State == model.RunSkipped {
		// 飛ばした回も記録に残るので、古いものを消して、20 回分に保つ。
		if pruneError := svc.store.Prune(ctx, job.ID, model.KeepRuns); pruneError != nil {
			slog.WarnContext(ctx, "古い実行を消せませんでした", "job_id", job.ID, "error", pruneError.Error())
		}
		return
	}
	svc.resume(ctx, recorded)
}

// advanceOpen は、動いている実行と、片付けが残っている実行を進める。
func (svc *JobService) advanceOpen(ctx context.Context) {
	now := svc.clock()
	runs, openError := svc.store.Open(ctx, now.Add(-resumeAfter), openBatch)
	if openError != nil {
		slog.WarnContext(ctx, "進める実行を読めませんでした", "error", openError.Error())
		return
	}
	for _, run := range runs {
		svc.resume(ctx, run)
	}
}

// resume は、実行 1 つを、今の状態から先へ進める。失敗は、ログに残して次の回に任せる。
func (svc *JobService) resume(ctx context.Context, run model.Run) {
	project, lookupError := svc.lookup.FindByID(ctx, run.ProjectID)
	if lookupError != nil || project.Status == projectmodel.StatusDeleting || project.TenantID == "" {
		// プロジェクトが消えているか、消している途中。runtime の job は Tenant ごと消える。
		return
	}
	switch run.State {
	case model.RunQueued, model.RunStarting:
		svc.resumeStart(ctx, project, run)
	case model.RunRunning:
		if observeError := svc.observe(ctx, run); observeError != nil {
			slog.WarnContext(ctx, "実行の様子を確かめられませんでした", "run_id", run.ID, "error", observeError.Error())
			return
		}
		svc.cleanupIfFinished(ctx, project, run)
	default:
		svc.cleanup(ctx, project, run)
	}
}

// resumeStart は、動かし始める途中の実行を進める(落ちた後の続きや、通信の失敗のやり直し)。
func (svc *JobService) resumeStart(ctx context.Context, project projectmodel.Project, run model.Run) {
	if svc.clock().Sub(run.CreatedAt) > startGiveUp {
		svc.fail(ctx, run, "動かし始められないまま、時間が経ちました", true)
		return
	}
	job, jobError := svc.store.FindByID(ctx, run.JobID)
	if jobError != nil {
		return
	}
	if _, beginError := svc.begin(ctx, project, run, job.WorkloadID, false); beginError != nil {
		slog.WarnContext(ctx, "実行を動かし始められませんでした", "run_id", run.ID, "error", beginError.Error())
	}
	_ = svc.store.Touch(ctx, run.ID) // 記録できなくても、次の見回りで同じことが起きるだけ
}

// observe は、動いている実行を runtime で確かめて、終わっていれば結果を記録する(終わると、上限に数えなくなる)。
func (svc *JobService) observe(ctx context.Context, run model.Run) error {
	workload, getError := svc.runtime.GetWorkload(ctx, run.RuntimeWorkloadID)
	if runtime.IsStatus(getError, 404) {
		return svc.finish(ctx, run, repository.Result{State: model.RunFailed, Reason: "runtime の job が見つかりません(消された可能性があります)", FinishedAt: svc.clock(), Cleaned: true})
	}
	if getError != nil {
		return getError
	}
	switch workload.Status {
	case "succeeded":
		return svc.finish(ctx, run, resultOf(workload, model.RunSucceeded, "", svc.clock()))
	case "failed":
		return svc.finish(ctx, run, resultOf(workload, model.RunFailed, failureReason(workload), svc.clock()))
	case "deleting":
		return svc.finish(ctx, run, resultOf(workload, model.RunFailed, "実行の途中で、job が消されました", svc.clock()))
	default:
		return nil
	}
}

// finish は、結果を記録する(すでに誰かが記録していても、エラーにしない)。
func (svc *JobService) finish(ctx context.Context, run model.Run, result repository.Result) error {
	if _, finishError := svc.store.Finish(ctx, run.ID, result); finishError != nil {
		return finishError
	}
	return nil
}

// resultOf は、runtime の job の結果を、記録する形にする。
func resultOf(workload runtime.Workload, state string, reason string, now time.Time) repository.Result {
	finished := now.UTC()
	if workload.FinishedAt != nil {
		finished = workload.FinishedAt.UTC()
	}
	return repository.Result{State: state, Reason: reason, ExitCode: workload.ExitCode, FinishedAt: finished, RuntimeWorkloadID: workload.ID}
}

// failureReason は、失敗した job の理由の文を返す(runtime の理由、無ければ終了コード)。
func failureReason(workload runtime.Workload) string {
	var messages []string
	for _, reason := range workload.Reasons {
		if reason.Message != "" {
			messages = append(messages, reason.Message)
		}
	}
	switch {
	case len(messages) > 0:
		return strings.Join(messages, " / ")
	case workload.ExitCode != nil:
		return fmt.Sprintf("終了コード %d で終わりました", *workload.ExitCode)
	default:
		return "失敗しました"
	}
}

// cleanupIfFinished は、今終わったばかりの実行を読み直して、片付けに進む(ログは少し待ってから)。
func (svc *JobService) cleanupIfFinished(ctx context.Context, project projectmodel.Project, run model.Run) {
	if current := svc.reload(ctx, run); current.Finished() {
		svc.cleanup(ctx, project, current)
	}
}

// cleanup は、終わった実行の、ログを PaaS に写して(runtime がログを消す前に)、runtime の job を消す。どちらも、やり直せる。
// ログを写せなくても、10 分経ったら、あきらめて job を消す(迷子を残さない)。
func (svc *JobService) cleanup(ctx context.Context, project projectmodel.Project, run model.Run) {
	if run.Cleaned {
		return
	}
	waited := svc.clock().Sub(run.FinishedAt)
	if !run.LogsSaved && run.RuntimeWorkloadID != "" {
		if waited < logSettle {
			return
		}
		if saveError := svc.saveLogs(ctx, project, run); saveError != nil {
			slog.WarnContext(ctx, "ログを写せませんでした", "run_id", run.ID, "error", saveError.Error())
			if waited < logGiveUp {
				return
			}
			_ = svc.store.SaveLogs(ctx, run.ID, "[]", true) // あきらめて空で残す。失敗しても、次の回にやり直すだけ
		}
	}
	if removeError := svc.removeRuntime(ctx, project.TenantID, run); removeError != nil {
		slog.WarnContext(ctx, "runtime の job を消せませんでした", "run_id", run.ID, "error", removeError.Error())
		return
	}
	if markError := svc.store.MarkCleaned(ctx, run.ID); markError != nil {
		slog.WarnContext(ctx, "実行を片付け済みにできませんでした", "run_id", run.ID, "error", markError.Error())
		return
	}
	if pruneError := svc.store.Prune(ctx, run.JobID, model.KeepRuns); pruneError != nil {
		slog.WarnContext(ctx, "古い実行を消せませんでした", "job_id", run.JobID, "error", pruneError.Error())
	}
}

// removeRuntime は、実行の runtime の job を消す。ID が分からなければ(作った後、記録する前に落ちた)、名前から探す。無ければ何もしない。
func (svc *JobService) removeRuntime(ctx context.Context, tenantID string, run model.Run) error {
	workloadID := run.RuntimeWorkloadID
	if workloadID == "" {
		found, findError := svc.findRuntimeByName(ctx, tenantID, model.RuntimeName(run.ID))
		if findError != nil {
			return findError
		}
		if found == nil {
			return nil
		}
		workloadID = found.ID
	}
	if deleteError := svc.runtime.DeleteWorkload(ctx, workloadID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		return deleteError
	}
	return nil
}
