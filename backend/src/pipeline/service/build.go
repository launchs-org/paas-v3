package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	jobmodel "github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// gibibyteMB は、GiB を MB にする数(runtime は GiB 単位)。
const gibibyteMB = 1024

// plan は、定義の種類に合わせて、実行の内容を組み立てる。
func (svc *PipelineService) plan(ctx context.Context, pipeline model.Pipeline) (Plan, error) {
	if pipeline.Builtin() {
		if svc.builtin == nil {
			return Plan{}, apperror.Conflict("build_unavailable", "この PaaS では、リポジトリからのビルドを使えません")
		}
		return svc.builtin.Plan(ctx, pipeline)
	}
	request, steps, buildError := svc.build(ctx, pipeline)
	if buildError != nil {
		return Plan{}, buildError
	}
	cpuMillis, memoryMB := pipeline.Peak()
	return Plan{Request: request, Steps: steps, CPUMillis: cpuMillis, MemoryMB: memoryMB, WorkspaceMB: pipeline.WorkspaceMB}, nil
}

// build は、定義の今の内容と spec の今の版から、runtime に送る要求と、実行の step の記録を作る。名前は、回の番号が決まってから入れる。
// step ごとの環境変数と設定ファイルは、その step の spec のものだけを入れる(他の step の秘密の値が渡らないように)。
func (svc *PipelineService) build(ctx context.Context, pipeline model.Pipeline) (runtime.CreatePipelineRequest, []model.RunStep, error) {
	shared, sharedError := svc.store.SharedVolumeNames(ctx, pipeline.ProjectID)
	if sharedError != nil {
		return runtime.CreatePipelineRequest{}, nil, apperror.Internal(sharedError)
	}
	request := runtime.CreatePipelineRequest{TimeoutSeconds: pipeline.TimeoutSeconds}
	if pipeline.WorkspaceMB > 0 {
		request.Workspace = &runtime.Workspace{SizeGiB: pipeline.WorkspaceMB / gibibyteMB, Path: pipeline.WorkspacePath}
	}
	records := make([]model.RunStep, 0, len(pipeline.Steps))
	for _, step := range pipeline.Steps {
		specName, content, contentError := svc.specs.Content(ctx, pipeline.ProjectID, step.SpecID)
		if contentError != nil {
			return runtime.CreatePipelineRequest{}, nil, contentError
		}
		spec, specError := stepSpec(step, content, shared)
		if specError != nil {
			return runtime.CreatePipelineRequest{}, nil, specError
		}
		svc.registry.Attach(pipeline.ProjectID, &spec)
		request.Steps = append(request.Steps, runtime.PipelineStepInput{Name: step.Name, Spec: spec})
		records = append(records, model.RunStep{Name: step.Name, SpecName: specName, Command: step.Command, State: model.StepPending})
	}
	return request, records, nil
}

// stepSpec は、spec の中身に、step の大きさ、コマンド、やり直し、制限時間を合わせて、job 用の Spec にする。
// 引数、ポート、ヘルスチェックは外す。ボリュームは、共有のものを選んだ場所だけにつなぐ(ジョブと同じ)。
func stepSpec(step model.Step, content runtime.SpecInput, shared map[string]bool) (runtime.SpecInput, error) {
	argv, splitError := jobmodel.SplitCommand(step.Command)
	if splitError != nil {
		return runtime.SpecInput{}, apperror.InvalidRequest(splitError.Error())
	}
	var mounts []runtime.Mount
	for _, mount := range content.Mounts {
		if volume := step.Volumes[mount.Path]; shared[volume] {
			mounts = append(mounts, runtime.Mount{Volume: volume, Path: mount.Path, ReadOnly: mount.ReadOnly})
		}
	}
	retries, timeout := step.Retries, step.TimeoutSeconds
	resources := runtime.Resources{CPUMillis: step.CPUMillis, MemoryMiB: step.MemoryMB}
	return runtime.SpecInput{Image: content.Image, Command: argv, Env: content.Env, Files: content.Files, Resources: &resources, Mounts: mounts,
		Retries: &retries, TimeoutSeconds: &timeout}, nil
}
