package service

import (
	"context"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// Version は、反映した版の履歴 1 件。環境変数などの中身は含めない。
type Version struct {
	// Version は、版の番号。
	Version int `json:"version"`
	// Image は、その版のイメージ。
	Image string `json:"image"`
	// CPU はコア、MemoryMB は MB。
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// Current は、今動かすべき版か。
	Current bool `json:"current"`
	// CreatedAt は、この版を作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// Versions は、反映した版を新しい方から返す(「履歴」タブ)。
func (svc *WorkloadService) Versions(ctx context.Context, userID string, projectID string, workloadID string) ([]Version, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return nil, loadError
	}
	specs, listError := svc.runtime.ListSpecs(ctx, workload.ID)
	if listError != nil {
		return nil, runtime.ToAppError(listError)
	}
	versions := make([]Version, 0, len(specs))
	for _, spec := range specs {
		version := Version{Version: spec.Version, Image: spec.Image, Current: spec.Version == workload.SpecVersion, CreatedAt: spec.CreatedAt}
		if spec.Resources != nil {
			version.CPU = model.MillisToCores(spec.Resources.CPUMillis)
			version.MemoryMB = spec.Resources.MemoryMiB
		}
		versions = append(versions, version)
	}
	return versions, nil
}

// Rollback は、古い版に戻す。新しい版は作らず、今の版をその番号に向け直す。大きさが変わるので、上限を確かめる。
func (svc *WorkloadService) Rollback(ctx context.Context, userID string, projectID string, workloadID string, version int) (View, error) {
	project, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	if version < 1 {
		return View{}, apperror.InvalidRequest("版の番号は 1 以上にしてください")
	}
	target, getError := svc.runtime.GetSpec(ctx, workload.ID, version)
	if getError != nil {
		return View{}, runtime.ToAppError(getError)
	}
	var rolled runtime.Workload
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		entry, entryError := ledger.Workload(ctx, workloadID)
		if entryError != nil {
			return apperror.NotFound()
		}
		cpuMillis, memoryMB := entry.CPUMillis, entry.MemoryMB
		if target.Resources != nil {
			cpuMillis, memoryMB = target.Resources.CPUMillis, target.Resources.MemoryMiB
		}
		if limitError := ledger.Limits().CheckShape(ledger.Usage(), footprintOfLedger(entry), quotamodel.Footprint{CPUMillis: cpuMillis, MemoryMB: memoryMB, Count: entry.Count}); limitError != nil {
			return limitError
		}
		result, rollbackError := svc.runtime.RollbackWorkload(ctx, workload.ID, version)
		if rollbackError != nil {
			return rollbackError
		}
		rolled = result
		return ledger.SetWorkloadShape(ctx, entry.ID, cpuMillis, memoryMB, entry.Count)
	})
	if lockError != nil {
		return View{}, svc.convert(lockError)
	}
	return svc.view(ctx, project, rolled)
}

// Instances は、動いているコンテナの一覧を返す。
func (svc *WorkloadService) Instances(ctx context.Context, userID string, projectID string, workloadID string) ([]runtime.Instance, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return nil, loadError
	}
	instances, listError := svc.runtime.ListInstances(ctx, workload.ID)
	if listError != nil {
		return nil, runtime.ToAppError(listError)
	}
	if instances == nil {
		instances = []runtime.Instance{}
	}
	return instances, nil
}

// History は、状態の履歴と、終わったコンテナの履歴。
type History struct {
	// Events は、状態の変わり目(新しい順)。
	Events []runtime.WorkloadEvent `json:"events"`
	// Exits は、終わったコンテナ(なぜ、いつ終わったか)。
	Exits []runtime.InstanceExit `json:"exits"`
}

// History は、「いつ落ちて、いつ直ったか」を返す。
func (svc *WorkloadService) History(ctx context.Context, userID string, projectID string, workloadID string) (History, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return History{}, loadError
	}
	events, eventsError := svc.runtime.ListEvents(ctx, workload.ID, 50)
	if eventsError != nil {
		return History{}, runtime.ToAppError(eventsError)
	}
	exits, exitsError := svc.runtime.ListInstanceExits(ctx, workload.ID, 50)
	if exitsError != nil {
		return History{}, runtime.ToAppError(exitsError)
	}
	if events == nil {
		events = []runtime.WorkloadEvent{}
	}
	if exits == nil {
		exits = []runtime.InstanceExit{}
	}
	return History{Events: events, Exits: exits}, nil
}
