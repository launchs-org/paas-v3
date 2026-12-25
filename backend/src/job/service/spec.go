package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/job/model"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// specGone は、ジョブの spec が無いときのエラー。
func specGone() *apperror.Error {
	return apperror.Conflict("spec_missing", "ジョブの spec が見つかりません。ジョブの設定で、別の spec を選んでください")
}

// buildSpec は、spec の今の版に、ジョブの大きさとコマンドを合わせて、ジョブ用の Spec にする。
// 引数、ポート、ヘルスチェックは外す。ボリュームは、共有のものを選んだ場所だけにつなぐ(専有のボリュームは、runtime の決まりで 1 つのワークロードからしかつなげないため)。
// やり直しは 0 回、時間の上限は 1 時間にする(同じ処理を、知らないうちに何度も動かさないため)。
func (svc *JobService) buildSpec(ctx context.Context, project projectmodel.Project, job model.Job) (runtime.SpecInput, error) {
	argv, splitError := model.SplitCommand(job.Command)
	if splitError != nil {
		return runtime.SpecInput{}, apperror.InvalidRequest(splitError.Error())
	}
	if job.SpecID == "" {
		return runtime.SpecInput{}, specGone()
	}
	_, content, contentError := svc.specs.Content(ctx, project.ID, job.SpecID)
	if apiError, ok := apperror.As(contentError); ok && apiError.Status == 404 {
		return runtime.SpecInput{}, specGone()
	}
	if contentError != nil {
		return runtime.SpecInput{}, contentError
	}
	shared, sharedError := svc.store.SharedVolumeNames(ctx, project.ID)
	if sharedError != nil {
		return runtime.SpecInput{}, apperror.Internal(sharedError)
	}
	var mounts []runtime.Mount
	for _, mount := range content.Mounts {
		if volume := job.Volumes[mount.Path]; shared[volume] {
			mounts = append(mounts, runtime.Mount{Volume: volume, Path: mount.Path, ReadOnly: mount.ReadOnly})
		}
	}
	retries, timeout := 0, model.TimeoutSeconds
	resources := runtime.Resources{CPUMillis: job.CPUMillis, MemoryMiB: job.MemoryMB}
	return runtime.SpecInput{Image: content.Image, Command: argv, Env: content.Env, Files: content.Files, Resources: &resources, Mounts: mounts, Retries: &retries, TimeoutSeconds: &timeout}, nil
}
