package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// refresh は、動いている実行の様子を runtime で確かめて、記録する。確かめられなければ、今の値を返す。
func (svc *PipelineService) refresh(ctx context.Context, run model.Run) model.Run {
	if run.State != model.RunRunning {
		return run
	}
	if observeError := svc.observe(ctx, run); observeError != nil {
		slog.WarnContext(ctx, "実行の様子を確かめられませんでした", "run_id", run.ID, "error", observeError.Error())
		return run
	}
	return svc.reload(ctx, run)
}

// observe は、running の実行を runtime で確かめて、step の様子と結果を記録する(終わると、上限に数えなくなる)。
func (svc *PipelineService) observe(ctx context.Context, run model.Run) error {
	pipeline, getError := svc.runtime.GetPipeline(ctx, run.RuntimePipelineID)
	var next model.Run
	switch {
	case runtime.IsStatus(getError, 404):
		now := svc.clock()
		next = run
		next.State, next.Reason, next.FinishedAt, next.Cleaned, next.Steps = model.RunFailed, "基盤のパイプラインが見つかりません(消された可能性があります)", now, true, run.FailedSteps(now)
	case getError != nil:
		return getError
	default:
		next = observed(run, pipeline, svc.clock())
	}
	_, recordError := svc.store.Record(ctx, next, []string{model.RunRunning})
	return recordError
}

// observed は、runtime の様子を、実行の記録にする。step は順番で対応する(runtime は、送った順で返す)。
func observed(run model.Run, pipeline runtime.Pipeline, now time.Time) model.Run {
	next := run
	next.RuntimePipelineID = pipeline.ID
	next.State = model.RunRunning
	if next.StartedAt.IsZero() {
		next.StartedAt = now
	}
	next.Steps = make([]model.RunStep, len(run.Steps))
	copy(next.Steps, run.Steps)
	for index := range next.Steps {
		if index >= len(pipeline.Steps) {
			break
		}
		applyStep(&next.Steps[index], pipeline.Steps[index])
	}
	finished := now.UTC()
	if pipeline.FinishedAt != nil {
		finished = pipeline.FinishedAt.UTC()
	}
	switch pipeline.Status {
	case "succeeded":
		next.State, next.FinishedAt = model.RunSucceeded, finished
	case "failed":
		next.State, next.FinishedAt, next.Reason = model.RunFailed, finished, failureReason(pipeline)
	case "deleting":
		next.State, next.FinishedAt, next.Reason = model.RunFailed, finished, "実行の途中で、基盤のパイプラインが消されました"
		next.Steps = next.FailedSteps(finished)
	default:
	}
	return next
}

// applyStep は、runtime の step の様子を、記録に写す。
func applyStep(record *model.RunStep, step runtime.PipelineStep) {
	record.RuntimeWorkloadID = step.WorkloadID
	switch step.Status {
	case model.StepPending, model.StepRunning, model.StepSucceeded, model.StepFailed, model.StepSkipped:
		record.State = step.Status
	default:
		return // deleting などは、前の様子のままにする
	}
	record.Reason = messagesOf(step.Reasons)
	record.ExitCode = step.ExitCode
	if step.Output != nil {
		record.Output = *step.Output
	}
	if step.FinishedAt != nil {
		record.FinishedAt = step.FinishedAt.UTC()
	}
}

// messagesOf は、理由の説明をつなげる。
func messagesOf(reasons []runtime.Reason) string {
	var messages []string
	for _, reason := range reasons {
		if reason.Message != "" {
			messages = append(messages, reason.Message)
		}
	}
	return strings.Join(messages, " / ")
}

// failureReason は、失敗したパイプラインの理由の文を返す。
func failureReason(pipeline runtime.Pipeline) string {
	if pipeline.Reason != nil && *pipeline.Reason == "timeout" {
		return "全体の制限時間を超えたので、止めました"
	}
	for _, step := range pipeline.Steps {
		if step.Status == model.StepFailed {
			return fmt.Sprintf("step「%s」が失敗しました", step.Name)
		}
	}
	return "失敗しました"
}
