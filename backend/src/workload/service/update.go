package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// Update は、送った項目だけを変えた新しい Spec を、runtime に送る(反映する)。
func (svc *WorkloadService) Update(ctx context.Context, userID string, projectID string, workloadID string, change model.SpecChange) (View, error) {
	return svc.Mutate(ctx, userID, projectID, workloadID, func(spec *runtime.SpecInput) error {
		if applyError := change.Apply(spec); applyError != nil {
			return apperror.InvalidRequest(applyError.Error())
		}
		return nil
	})
}

// Mutate は、今の Spec(秘密の値を含む)に変更を当てて、新しい版として送る。ポートやボリュームの足し引きも、これを通る。
// 読む、変える、送る、保存するを、利用者の上限の行のロックの中で行う(同時に 2 つ変えても、先の変更が消えない)。
// 送る前に、暗号化した控えを別の接続で残し、送った後の保存はロックのトランザクションの中で行う。
func (svc *WorkloadService) Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (View, error) {
	project, _, _, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	var updated runtime.Workload
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		entry, entryError := ledger.Workload(ctx, workloadID)
		if entryError != nil {
			return apperror.NotFound()
		}
		workload, getError := svc.runtime.GetWorkload(ctx, workloadID)
		if getError != nil {
			return getError
		}
		spec, specError := svc.currentSpecIn(ctx, ledger, workload)
		if specError != nil {
			return specError
		}
		if mutateError := mutate(&spec); mutateError != nil {
			return mutateError
		}
		if spec.Resources == nil {
			spec.Resources = &runtime.Resources{CPUMillis: model.DefaultCPUMillis, MemoryMiB: model.DefaultMemoryMB}
		}
		forceSecret(&spec)
		model.PruneHealthCheck(&spec)
		// 大きさを変えるときだけ、種類を確かめる(種類ができる前の大きさのものも、中身は直せる)。
		shape := model.Shape{CPUMillis: spec.Resources.CPUMillis, MemoryMB: spec.Resources.MemoryMiB, Count: entry.Count}
		if shape.CPUMillis != entry.CPUMillis || shape.MemoryMB != entry.MemoryMB {
			if sizeError := model.ValidateSize(shape.CPUMillis, shape.MemoryMB); sizeError != nil {
				return apperror.InvalidRequest(sizeError.Error())
			}
		}
		limitError := ledger.Limits().CheckShape(ledger.Usage(), footprintOfLedger(entry), quotamodel.Footprint{CPUMillis: shape.CPUMillis, MemoryMB: shape.MemoryMB, Count: entry.Count})
		if limitError != nil {
			return limitError
		}
		if keepError := svc.keepBeforeSend(ctx, workloadID, spec); keepError != nil {
			return keepError
		}
		// 認証情報は、送る写しにだけ足す(保存する控えには入れない)。
		send := spec
		svc.registry.Attach(project.ID, &send)
		result, sendError := svc.runtime.CreateSpec(ctx, workloadID, send)
		if sendError != nil {
			return sendError
		}
		updated = result
		sealed, sealError := svc.sealSpec(spec)
		if sealError != nil {
			return sealError
		}
		if saveError := ledger.SaveSpec(ctx, workloadID, result.SpecVersion, sealed); saveError != nil {
			return saveError
		}
		return ledger.SetWorkloadShape(ctx, entry.ID, shape.CPUMillis, shape.MemoryMB, entry.Count)
	})
	if lockError != nil {
		return View{}, svc.convert(lockError)
	}
	return svc.view(ctx, project, updated)
}

// footprintOfLedger は、ロックの中で読み直した台帳のワークロードが使う量を返す。
func footprintOfLedger(entry quotamodel.WorkloadEntry) quotamodel.Footprint {
	return quotamodel.Footprint{CPUMillis: entry.CPUMillis, MemoryMB: entry.MemoryMB, Count: entry.Count}
}
