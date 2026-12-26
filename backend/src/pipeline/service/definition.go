package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/pipeline/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// apply は、入力を検証して定義に反映し、step の spec がこのプロジェクトにあることを確かめる(他人のものや無いものは 404)。
func (svc *PipelineService) apply(ctx context.Context, pipeline *model.Pipeline, input model.Input) error {
	if applyError := pipeline.Apply(input, svc.clock()); applyError != nil {
		return apperror.InvalidRequest(applyError.Error())
	}
	for _, step := range pipeline.Steps {
		if _, _, contentError := svc.specs.Content(ctx, pipeline.ProjectID, step.SpecID); contentError != nil {
			return contentError
		}
	}
	return nil
}

// Create は、定義を作る。
func (svc *PipelineService) Create(ctx context.Context, userID string, projectID string, input model.Input) (PipelineView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return PipelineView{}, projectError
	}
	now := svc.clock()
	pipeline := model.Pipeline{ID: ids.New(), ProjectID: project.ID, UserID: userID, CreatedAt: now}
	if applyError := svc.apply(ctx, &pipeline, input); applyError != nil {
		return PipelineView{}, applyError
	}
	if createError := svc.store.Create(ctx, pipeline); createError != nil {
		return PipelineView{}, convert(createError)
	}
	return svc.Get(ctx, userID, project.ID, pipeline.ID)
}

// Update は、定義を置き換える。動いている回は、起動の時点の内容のまま進む。
func (svc *PipelineService) Update(ctx context.Context, userID string, projectID string, pipelineID string, input model.Input) (PipelineView, error) {
	_, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return PipelineView{}, findError
	}
	if pipeline.Builtin() {
		return PipelineView{}, builtinError()
	}
	if applyError := svc.apply(ctx, &pipeline, input); applyError != nil {
		return PipelineView{}, applyError
	}
	if updateError := svc.store.Update(ctx, pipeline); updateError != nil {
		return PipelineView{}, convert(updateError)
	}
	return svc.Get(ctx, userID, projectID, pipelineID)
}

// find は、プロジェクトの中の定義を探す。他人のものは 404。
func (svc *PipelineService) find(ctx context.Context, userID string, projectID string, pipelineID string) (projectmodel.Project, model.Pipeline, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectmodel.Project{}, model.Pipeline{}, projectError
	}
	pipeline, findError := svc.store.Find(ctx, project.ID, pipelineID)
	if findError != nil {
		return projectmodel.Project{}, model.Pipeline{}, convert(findError)
	}
	return project, pipeline, nil
}

// Get は、定義を、いちばん新しい実行と一緒に返す。
func (svc *PipelineService) Get(ctx context.Context, userID string, projectID string, pipelineID string) (PipelineView, error) {
	_, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return PipelineView{}, findError
	}
	runs, runsError := svc.store.ListRuns(ctx, pipeline.ID, 1)
	if runsError != nil {
		return PipelineView{}, convert(runsError)
	}
	var last *model.Run
	if len(runs) > 0 {
		refreshed := svc.refresh(ctx, runs[0])
		last = &refreshed
	}
	return PipelineViewOf(pipeline, last), nil
}

// List は、プロジェクトの定義を、いちばん新しい実行と一緒に返す。
func (svc *PipelineService) List(ctx context.Context, userID string, projectID string) ([]PipelineView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	pipelines, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, convert(listError)
	}
	last, lastError := svc.store.LastRuns(ctx, project.ID)
	if lastError != nil {
		return nil, convert(lastError)
	}
	views := make([]PipelineView, 0, len(pipelines))
	for _, pipeline := range pipelines {
		var latest *model.Run
		if run, found := last[pipeline.ID]; found {
			refreshed := svc.refresh(ctx, run)
			latest = &refreshed
		}
		views = append(views, PipelineViewOf(pipeline, latest))
	}
	return views, nil
}

// Delete は、定義と実行の記録を消す。動いている実行があれば 409。
// runtime に残っている終わった実行があれば、先に消す(記録を消した後に、消す手がかりが無くならないようにするため)。
func (svc *PipelineService) Delete(ctx context.Context, userID string, projectID string, pipelineID string) error {
	project, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return findError
	}
	if pipeline.Builtin() {
		return builtinError()
	}
	return svc.remove(ctx, project, pipeline)
}

// CreateBuiltin は、組み込みの定義を作る(platformbuild が、持ち主を確かめた後に呼ぶ)。
func (svc *PipelineService) CreateBuiltin(ctx context.Context, pipeline model.Pipeline) error {
	if createError := svc.store.Create(ctx, pipeline); createError != nil {
		return convert(createError)
	}
	return nil
}

// RemoveBuiltin は、組み込みの定義を消す(ビルドの登録の解除)。利用者の定義は消せない(404)。
func (svc *PipelineService) RemoveBuiltin(ctx context.Context, userID string, projectID string, pipelineID string) error {
	project, pipeline, findError := svc.find(ctx, userID, projectID, pipelineID)
	if findError != nil {
		return findError
	}
	if !pipeline.Builtin() {
		return apperror.NotFound()
	}
	return svc.remove(ctx, project, pipeline)
}

// builtinError は、組み込みの定義を変えようとしたときのエラー。
func builtinError() error {
	return apperror.Conflict("builtin_pipeline", "組み込みのパイプラインは、変更も削除もできません")
}

// remove は、定義と記録を消す。runtime に残っている実行があれば、先に消す。
func (svc *PipelineService) remove(ctx context.Context, project projectmodel.Project, pipeline model.Pipeline) error {
	for attempt := 0; attempt < 2; attempt++ {
		deleteError := svc.store.Delete(ctx, pipeline.ID)
		if !errors.Is(deleteError, repository.ErrRunsLeft) {
			return convert(deleteError)
		}
		runs, listError := svc.store.UnfinishedRuns(ctx, pipeline.ID)
		if listError != nil {
			return convert(listError)
		}
		for _, run := range runs {
			// runtime の ID の無い実行は、作る要求がまだ処理中のことがある。名前で見つからないうちに記録を消すと、
			// 後からできたものが残るので、adoptWindow が過ぎるまで待ってもらう。
			if run.RuntimePipelineID == "" && svc.clock().Sub(run.FinishedAt) < adoptWindow {
				return apperror.Conflict("pipeline_busy", "実行の後片付けが完了していません。2 分ほどしてからやり直してください")
			}
			if removeError := svc.removeRuntime(ctx, project.TenantID, run); removeError != nil {
				slog.WarnContext(ctx, "runtime のパイプラインを消せませんでした", "run_id", run.ID, "error", removeError.Error())
				return runtime.ToAppError(removeError)
			}
			if markError := svc.store.MarkCleaned(ctx, run.ID); markError != nil {
				return convert(markError)
			}
		}
	}
	return apperror.Conflict("pipeline_busy", "実行の後片付けが完了していません。しばらくしてからやり直してください")
}
