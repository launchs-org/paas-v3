package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/job/model"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
	workloadrepo "github.com/launchs-org/paas-v3/src/workload/repository"
)

// workloadGone は、写す元のワークロードが無いときのエラー。
func workloadGone() *apperror.Error {
	return apperror.Conflict("workload_missing", "ジョブの元のワークロードが見つかりません。ジョブの設定で、別のワークロードを選んでください")
}

// buildSpec は、ワークロードの今の Spec(環境変数と設定ファイルの値も含む)を写して、ジョブ用の Spec にする。
// コマンドは替えて、引数、ポート、ヘルスチェックは外す。専有のボリュームは外す(runtime の決まりで、専有のボリュームは 1 つのワークロードからしかつなげないため)。共有のボリュームはつなぐ。
// やり直しは 0 回、時間の上限は 1 時間にする(同じ処理を、知らないうちに何度も動かさないため)。
func (svc *JobService) buildSpec(ctx context.Context, project projectmodel.Project, workloadID string, command string) (runtime.SpecInput, error) {
	argv, splitError := model.SplitCommand(command)
	if splitError != nil {
		return runtime.SpecInput{}, apperror.InvalidRequest(splitError.Error())
	}
	spec, specError := svc.workloadSpec(ctx, project, workloadID)
	if specError != nil {
		return runtime.SpecInput{}, specError
	}
	shared, sharedError := svc.store.SharedVolumeNames(ctx, project.ID)
	if sharedError != nil {
		return runtime.SpecInput{}, apperror.Internal(sharedError)
	}
	var mounts []runtime.Mount
	for _, mount := range spec.Mounts {
		if shared[mount.Volume] {
			mounts = append(mounts, mount)
		}
	}
	retries, timeout := 0, model.TimeoutSeconds
	resources := runtime.Resources{CPUMillis: workloadmodel.DefaultCPUMillis, MemoryMiB: workloadmodel.DefaultMemoryMB}
	if spec.Resources != nil {
		resources = *spec.Resources
		if resources.CPUMillis == 0 {
			resources.CPUMillis = workloadmodel.DefaultCPUMillis
		}
		if resources.MemoryMiB == 0 {
			resources.MemoryMiB = workloadmodel.DefaultMemoryMB
		}
	}
	return runtime.SpecInput{Image: spec.Image, Command: argv, Env: spec.Env, Files: spec.Files, Resources: &resources, Mounts: mounts, Retries: &retries, TimeoutSeconds: &timeout}, nil
}

// workloadSpec は、ワークロードの今の版の Spec を、秘密の値も含めて返す。
// 送ったときに暗号化して残した控えを読む。控えが無ければ runtime の Spec で代えるが、秘密の項目があれば値が分からないので 409。
func (svc *JobService) workloadSpec(ctx context.Context, project projectmodel.Project, workloadID string) (runtime.SpecInput, error) {
	if _, findError := svc.workloads.Find(ctx, project.ID, workloadID); findError != nil {
		if errors.Is(findError, workloadrepo.ErrNotFound) {
			return runtime.SpecInput{}, workloadGone()
		}
		return runtime.SpecInput{}, apperror.Internal(findError)
	}
	workload, getError := svc.runtime.GetWorkload(ctx, workloadID)
	if runtime.IsStatus(getError, 404) {
		return runtime.SpecInput{}, workloadGone()
	}
	if getError != nil {
		return runtime.SpecInput{}, runtime.ToAppError(getError)
	}
	sealed, loadError := svc.workloads.LoadSpec(ctx, workloadID, workload.SpecVersion)
	if loadError == nil {
		return svc.openSpec(sealed)
	}
	if !errors.Is(loadError, workloadrepo.ErrNotFound) {
		return runtime.SpecInput{}, apperror.Internal(loadError)
	}
	remote, remoteError := svc.runtime.GetSpec(ctx, workloadID, workload.SpecVersion)
	if remoteError != nil {
		return runtime.SpecInput{}, runtime.ToAppError(remoteError)
	}
	return specFromRuntime(remote)
}

// openSpec は、暗号化した Spec の控えを開く。
func (svc *JobService) openSpec(sealed []byte) (runtime.SpecInput, error) {
	plain, openError := svc.box.Open(sealed)
	if openError != nil {
		return runtime.SpecInput{}, apperror.Conflict("spec_unreadable", "保存した設定を読めません。ワークロードの環境変数と設定ファイルを入れ直してください")
	}
	var spec runtime.SpecInput
	if unmarshalError := json.Unmarshal(plain, &spec); unmarshalError != nil {
		return runtime.SpecInput{}, apperror.Internal(unmarshalError)
	}
	return spec, nil
}

// specFromRuntime は、runtime の Spec を送る形に戻す。秘密の値は分からないので、あれば 409。
func specFromRuntime(remote runtime.Spec) (runtime.SpecInput, error) {
	unavailable := apperror.Conflict("secret_unavailable", "秘密の値が分からないため、ジョブを動かせません。ワークロードの環境変数と設定ファイルを入れ直してください")
	spec := runtime.SpecInput{Image: remote.Image, Env: nil, Resources: remote.Resources, Mounts: remote.Mounts}
	for _, item := range remote.Env {
		if item.Secret || item.Value == nil {
			return runtime.SpecInput{}, unavailable
		}
		spec.Env = append(spec.Env, runtime.EnvVarInput{Name: item.Name, Value: *item.Value})
	}
	for _, item := range remote.Files {
		if item.Secret || item.Content == nil {
			return runtime.SpecInput{}, unavailable
		}
		spec.Files = append(spec.Files, runtime.FileInput{Path: item.Path, Content: *item.Content})
	}
	return spec, nil
}
