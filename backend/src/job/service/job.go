package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/job/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// Input は、ジョブを作る、変えるときの入力。
type Input struct {
	// Name は、ジョブの名前。SpecID は、起動する spec。Command は、コマンド。
	Name    string
	SpecID  string
	Command string
	// CPUMillis と MemoryMB は、大きさ(0 は既定)。Volumes は、データの場所ごとのボリュームの名前。
	CPUMillis int
	MemoryMB  int
	Volumes   map[string]string
	// Schedule は、予定。
	Schedule model.ScheduleInput
}

// jobInput は、入力に、spec の名前と大きさの既定値を補って、model の入力にする。spec がこのプロジェクトに無ければ 400。
func (svc *JobService) jobInput(ctx context.Context, project projectmodel.Project, input Input) (model.JobInput, error) {
	name, _, contentError := svc.specs.Content(ctx, project.ID, input.SpecID)
	if apiError, ok := apperror.As(contentError); ok && apiError.Status == 404 {
		return model.JobInput{}, apperror.InvalidRequest("spec が見つかりません")
	}
	if contentError != nil {
		return model.JobInput{}, contentError
	}
	cpuMillis, memoryMB := input.CPUMillis, input.MemoryMB
	if cpuMillis == 0 {
		cpuMillis = workloadmodel.DefaultCPUMillis
	}
	if memoryMB == 0 {
		memoryMB = workloadmodel.DefaultMemoryMB
	}
	if _, shapeError := workloadmodel.NewShape(cpuMillis, memoryMB, 1); shapeError != nil {
		return model.JobInput{}, apperror.InvalidRequest(shapeError.Error())
	}
	return model.JobInput{Name: input.Name, SpecID: input.SpecID, SpecName: name, Command: input.Command, CPUMillis: cpuMillis, MemoryMB: memoryMB, Volumes: input.Volumes, Schedule: input.Schedule}, nil
}

// convert は、保存先のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrNameTaken):
		return apperror.Conflict("name_taken", "同じ名前のジョブがすでにあります")
	case errors.Is(err, repository.ErrTooMany):
		return apperror.Conflict("job_limit", "ジョブの数が上限(50)に達しています")
	case errors.Is(err, repository.ErrRunInFlight):
		return apperror.Conflict("job_running", "前の回がまだ動いています。終わってからやり直してください")
	default:
		if _, ok := apperror.As(err); ok {
			return err
		}
		return apperror.Internal(err)
	}
}

// Create は、ジョブを作る。次の実行の時刻も決める。
func (svc *JobService) Create(ctx context.Context, userID string, projectID string, input Input) (JobView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return JobView{}, projectError
	}
	modelInput, inputError := svc.jobInput(ctx, project, input)
	if inputError != nil {
		return JobView{}, inputError
	}
	job, jobError := model.NewJob(ids.New(), project.ID, userID, modelInput, svc.clock())
	if jobError != nil {
		return JobView{}, apperror.InvalidRequest(jobError.Error())
	}
	if createError := svc.store.Create(ctx, job); createError != nil {
		return JobView{}, convert(createError)
	}
	return JobViewOf(job, true, nil), nil
}

// find は、プロジェクトの中のジョブを探す。他人のものは 404。
func (svc *JobService) find(ctx context.Context, userID string, projectID string, jobID string) (projectmodel.Project, model.Job, bool, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectmodel.Project{}, model.Job{}, false, projectError
	}
	job, exists, findError := svc.store.Find(ctx, project.ID, jobID)
	if findError != nil {
		return projectmodel.Project{}, model.Job{}, false, convert(findError)
	}
	return project, job, exists, nil
}

// Get は、ジョブを返す。
func (svc *JobService) Get(ctx context.Context, userID string, projectID string, jobID string) (JobView, error) {
	_, job, exists, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return JobView{}, findError
	}
	runs, runsError := svc.store.ListRuns(ctx, job.ID, 1)
	if runsError != nil {
		return JobView{}, convert(runsError)
	}
	var last *model.Run
	if len(runs) > 0 {
		last = &runs[0]
	}
	return JobViewOf(job, exists, last), nil
}

// List は、プロジェクトのジョブを、いちばん新しい実行と一緒に返す。
func (svc *JobService) List(ctx context.Context, userID string, projectID string) ([]JobView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	listed, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, convert(listError)
	}
	last, lastError := svc.store.LastRuns(ctx, project.ID)
	if lastError != nil {
		return nil, convert(lastError)
	}
	views := make([]JobView, 0, len(listed))
	for _, item := range listed {
		var latest *model.Run
		if run, found := last[item.Job.ID]; found {
			latest = &run
		}
		views = append(views, JobViewOf(item.Job, item.SpecExists, latest))
	}
	return views, nil
}

// Update は、ジョブの内容(名前、spec、コマンド、予定)を置き換える。一時停止の状態は変えない。
func (svc *JobService) Update(ctx context.Context, userID string, projectID string, jobID string, input Input) (JobView, error) {
	project, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return JobView{}, findError
	}
	modelInput, inputError := svc.jobInput(ctx, project, input)
	if inputError != nil {
		return JobView{}, inputError
	}
	if applyError := job.Apply(modelInput, svc.clock()); applyError != nil {
		return JobView{}, apperror.InvalidRequest(applyError.Error())
	}
	if updateError := svc.store.Update(ctx, job); updateError != nil {
		return JobView{}, convert(updateError)
	}
	return svc.Get(ctx, userID, projectID, jobID)
}

// Pause は、ジョブを一時停止にする(次の時刻が無くなる。動いている回は止めない)。
func (svc *JobService) Pause(ctx context.Context, userID string, projectID string, jobID string) (JobView, error) {
	return svc.setEnabled(ctx, userID, projectID, jobID, false)
}

// Resume は、一時停止を解く。止まっていた間の分は実行せず、今より後の次の時刻から始める。
func (svc *JobService) Resume(ctx context.Context, userID string, projectID string, jobID string) (JobView, error) {
	return svc.setEnabled(ctx, userID, projectID, jobID, true)
}

// setEnabled は、一時停止と再開を行う。
func (svc *JobService) setEnabled(ctx context.Context, userID string, projectID string, jobID string, enabled bool) (JobView, error) {
	_, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return JobView{}, findError
	}
	if enabled {
		job.Resume(svc.clock())
	} else {
		job.Pause(svc.clock())
	}
	if updateError := svc.store.Update(ctx, job); updateError != nil {
		return JobView{}, convert(updateError)
	}
	return svc.Get(ctx, userID, projectID, jobID)
}

// Delete は、ジョブと実行の記録を消す。動いている実行があれば 409。
// runtime に残っている終わった job があれば、先に消す(記録を消した後に、消す手がかりが無くならないようにするため)。
func (svc *JobService) Delete(ctx context.Context, userID string, projectID string, jobID string) error {
	project, job, _, findError := svc.find(ctx, userID, projectID, jobID)
	if findError != nil {
		return findError
	}
	for attempt := 0; attempt < 2; attempt++ {
		deleteError := svc.store.Delete(ctx, job.ID)
		if !errors.Is(deleteError, repository.ErrRunsLeft) {
			return convert(deleteError)
		}
		if removeError := svc.removeLeftovers(ctx, project, job.ID); removeError != nil {
			return removeError
		}
	}
	return apperror.Conflict("job_busy", "実行の後片付けが終わっていません。しばらくしてからやり直してください")
}

// removeLeftovers は、ジョブの、runtime に残っている job を消して、片付け済みにする(ログは写さない。ジョブごと消えるため)。
func (svc *JobService) removeLeftovers(ctx context.Context, project projectmodel.Project, jobID string) error {
	runs, listError := svc.store.UnfinishedRuns(ctx, jobID)
	if listError != nil {
		return convert(listError)
	}
	for _, run := range runs {
		if removeError := svc.removeRuntime(ctx, project.TenantID, run); removeError != nil {
			slog.WarnContext(ctx, "runtime の job を消せませんでした", "run_id", run.ID, "error", removeError.Error())
			return runtime.ToAppError(removeError)
		}
		if markError := svc.store.MarkCleaned(ctx, run.ID); markError != nil {
			return convert(markError)
		}
	}
	return nil
}
