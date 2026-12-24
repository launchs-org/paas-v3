package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/repository"
)

// sealSpec は、Spec を JSON にして暗号化する(秘密の値を含むので、そのまま DB に入れない)。
func (svc *WorkloadService) sealSpec(spec runtime.SpecInput) ([]byte, error) {
	plain, marshalError := json.Marshal(spec)
	if marshalError != nil {
		return nil, apperror.Internal(marshalError)
	}
	sealed, sealError := svc.box.Seal(plain)
	if sealError != nil {
		return nil, apperror.Internal(sealError)
	}
	return sealed, nil
}

// keepBeforeSend は、runtime に送る前に、暗号化した Spec の控えを、ロックのトランザクションとは別の接続で残す。
// 送った後に保存が失敗しても、控えが残るので、以後も変更できる(控えの版は、次に付く版の見込み)。
func (svc *WorkloadService) keepBeforeSend(ctx context.Context, workloadID string, spec runtime.SpecInput) error {
	specs, listError := svc.runtime.ListSpecs(ctx, workloadID)
	if listError != nil {
		return runtime.ToAppError(listError)
	}
	next := 1
	for _, item := range specs {
		if item.Version >= next {
			next = item.Version + 1
		}
	}
	return svc.saveSpec(ctx, workloadID, next, spec)
}

// saveSpec は、送った Spec を版とともに保存する。
func (svc *WorkloadService) saveSpec(ctx context.Context, workloadID string, version int, spec runtime.SpecInput) error {
	sealed, sealError := svc.sealSpec(spec)
	if sealError != nil {
		return sealError
	}
	if saveError := svc.store.SaveSpec(ctx, workloadID, version, sealed); saveError != nil {
		return apperror.Internal(saveError)
	}
	return nil
}

// currentSpec は、ワークロードの今の版の Spec を、秘密の値も含めて返す。
// 保存した Spec を読み、無ければ runtime の Spec で代える。ただし runtime の Spec に秘密の項目があれば、値が分からないので 409 にする。
func (svc *WorkloadService) currentSpec(ctx context.Context, workload runtime.Workload) (runtime.SpecInput, error) {
	return svc.specAt(ctx, workload.ID, workload.SpecVersion, svc.store.LoadSpec)
}

// currentSpecIn は、ロックの中で、同じトランザクションの控えから今の Spec を読む。
func (svc *WorkloadService) currentSpecIn(ctx context.Context, ledger quotamodel.Ledger, workload runtime.Workload) (runtime.SpecInput, error) {
	load := func(ctx context.Context, workloadID string, version int) ([]byte, error) {
		sealed, loadError := ledger.LoadSpec(ctx, workloadID, version)
		if errors.Is(loadError, quotamodel.ErrNotInLedger) {
			return nil, repository.ErrNotFound
		}
		return sealed, loadError
	}
	return svc.specAt(ctx, workload.ID, workload.SpecVersion, load)
}

// forceSecret は、環境変数と設定ファイルを、すべて秘密として runtime に送る形にする(値は runtime が返さず、こちらが暗号化して持つ)。
func forceSecret(spec *runtime.SpecInput) {
	for index := range spec.Env {
		spec.Env[index].Secret = true
	}
	for index := range spec.Files {
		spec.Files[index].Secret = true
	}
}

// specAt は、指定の版の Spec を返す(保存した Spec が先、無ければ runtime の Spec)。
func (svc *WorkloadService) specAt(ctx context.Context, workloadID string, version int, load func(context.Context, string, int) ([]byte, error)) (runtime.SpecInput, error) {
	sealed, loadError := load(ctx, workloadID, version)
	if loadError == nil {
		plain, openError := svc.box.Open(sealed)
		if openError != nil {
			return runtime.SpecInput{}, apperror.Conflict("spec_unreadable", "保存した設定を読めません。環境変数と設定ファイルを入れ直してください")
		}
		var spec runtime.SpecInput
		if unmarshalError := json.Unmarshal(plain, &spec); unmarshalError != nil {
			return runtime.SpecInput{}, apperror.Internal(unmarshalError)
		}
		return spec, nil
	}
	if !errors.Is(loadError, repository.ErrNotFound) {
		return runtime.SpecInput{}, apperror.Internal(loadError)
	}
	remote, getError := svc.runtime.GetSpec(ctx, workloadID, version)
	if getError != nil {
		return runtime.SpecInput{}, runtime.ToAppError(getError)
	}
	return specFromRuntime(remote)
}

// specFromRuntime は、runtime の Spec を送る形に戻す。秘密の値は分からないので、あれば 409。
func specFromRuntime(remote runtime.Spec) (runtime.SpecInput, error) {
	spec := runtime.SpecInput{Image: remote.Image, Command: remote.Command, Args: remote.Args, Ports: remote.Ports,
		Resources: remote.Resources, HealthCheck: remote.HealthCheck, Mounts: remote.Mounts}
	for _, item := range remote.Env {
		if item.Secret || item.Value == nil {
			return runtime.SpecInput{}, apperror.Conflict("secret_unavailable", "秘密の値が分からないため、変更できません。環境変数と設定ファイルを入れ直してください")
		}
		spec.Env = append(spec.Env, runtime.EnvVarInput{Name: item.Name, Value: *item.Value})
	}
	for _, item := range remote.Files {
		if item.Secret || item.Content == nil {
			return runtime.SpecInput{}, apperror.Conflict("secret_unavailable", "秘密の値が分からないため、変更できません。環境変数と設定ファイルを入れ直してください")
		}
		spec.Files = append(spec.Files, runtime.FileInput{Path: item.Path, Content: *item.Content})
	}
	return spec, nil
}
