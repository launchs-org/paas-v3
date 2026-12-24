package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
	"github.com/launchs-org/paas-v3/src/workload/repository"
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
// 大きさが変わるときは、上限の行をロックして確かめる。中身が今の版と同じなら、runtime は版を増やさない。
func (svc *WorkloadService) Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (View, error) {
	project, entry, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	spec, specError := svc.currentSpec(ctx, workload)
	if specError != nil {
		return View{}, specError
	}
	if mutateError := mutate(&spec); mutateError != nil {
		return View{}, mutateError
	}
	if spec.Resources == nil {
		spec.Resources = &runtime.Resources{CPUMillis: model.DefaultCPUMillis, MemoryMiB: model.DefaultMemoryMB}
	}
	shape, shapeError := model.NewShape(spec.Resources.CPUMillis, spec.Resources.MemoryMiB, entry.Count)
	if shapeError != nil {
		return View{}, apperror.InvalidRequest(shapeError.Error())
	}
	var updated runtime.Workload
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		limitError := ledger.Limits().CheckShape(ledger.Usage(), footprintOf(entry), quotamodel.Footprint{CPUMillis: shape.CPUMillis, MemoryMB: shape.MemoryMB, Count: entry.Count})
		if limitError != nil {
			return limitError
		}
		result, sendError := svc.runtime.CreateSpec(ctx, workload.ID, spec)
		if sendError != nil {
			return sendError
		}
		updated = result
		return ledger.SetWorkloadShape(ctx, entry.ID, shape.CPUMillis, shape.MemoryMB, entry.Count)
	})
	if lockError != nil {
		return View{}, svc.convert(lockError)
	}
	if saveError := svc.saveSpec(ctx, updated.ID, updated.SpecVersion, spec); saveError != nil {
		return View{}, saveError
	}
	return svc.view(ctx, project, updated)
}

// footprintOf は、台帳のワークロードが今使っている量を返す。
func footprintOf(entry repository.Entry) quotamodel.Footprint {
	return quotamodel.Footprint{CPUMillis: entry.CPUMillis, MemoryMB: entry.MemoryMB, Count: entry.Count}
}
