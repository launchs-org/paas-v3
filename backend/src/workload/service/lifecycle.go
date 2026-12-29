package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// Scale は、台数を変える(0 〜 5)。増えるときは、CPU とメモリの上限を確かめる。
func (svc *WorkloadService) Scale(ctx context.Context, userID string, projectID string, workloadID string, count int) (View, error) {
	project, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	var scaled runtime.Workload
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		entry, entryError := ledger.Workload(ctx, workloadID)
		if entryError != nil {
			return apperror.NotFound()
		}
		// 大きさは変えないので、台数だけを確かめる(種類ができる前の大きさのものも、止めたり増やしたりできる)。
		if countError := model.ValidateCount(count); countError != nil {
			return apperror.InvalidRequest(countError.Error())
		}
		limitError := ledger.Limits().CheckShape(ledger.Usage(), footprintOfLedger(entry), quotamodel.Footprint{CPUMillis: entry.CPUMillis, MemoryMB: entry.MemoryMB, Count: count})
		if limitError != nil {
			return limitError
		}
		result, scaleError := svc.runtime.ScaleWorkload(ctx, workload.ID, count)
		if scaleError != nil {
			return scaleError
		}
		scaled = result
		return ledger.SetWorkloadShape(ctx, entry.ID, entry.CPUMillis, entry.MemoryMB, count)
	})
	if lockError != nil {
		return View{}, svc.convert(lockError)
	}
	return svc.view(ctx, project, scaled)
}

// Stop は、止める(台数を 0 にする)。ボリュームのデータは残る。
func (svc *WorkloadService) Stop(ctx context.Context, userID string, projectID string, workloadID string) (View, error) {
	return svc.Scale(ctx, userID, projectID, workloadID, 0)
}

// Start は、止めていたものをもう一度始める。台数を省くと 1。
func (svc *WorkloadService) Start(ctx context.Context, userID string, projectID string, workloadID string, count int) (View, error) {
	if count < 1 {
		count = 1
	}
	return svc.Scale(ctx, userID, projectID, workloadID, count)
}

// Restart は、中身を変えずに、起動し直す(1 台ずつ入れ替える)。
func (svc *WorkloadService) Restart(ctx context.Context, userID string, projectID string, workloadID string) (View, error) {
	project, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	restarted, restartError := svc.runtime.RestartWorkload(ctx, workload.ID)
	if restartError != nil {
		return View{}, runtime.ToAppError(restartError)
	}
	return svc.view(ctx, project, restarted)
}

// Delete は、ワークロードを消す。ルートが向いているものは、runtime が 409 にする(先にルートを消すか付け替える)。
func (svc *WorkloadService) Delete(ctx context.Context, userID string, projectID string, workloadID string) error {
	_, entry, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return loadError
	}
	if deleteError := svc.runtime.DeleteWorkload(ctx, workload.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		return runtime.ToAppError(deleteError)
	}
	// runtime は、本当に消え終わるまで deleting のまま残す。台帳も残して、画面に「削除中」を出し続ける
	// (もう無いと答えられたら、ここか、次に読んだときに消す)。
	if _, getError := svc.runtime.GetWorkload(ctx, entry.ID); runtime.IsStatus(getError, 404) {
		svc.dropMissing(ctx, userID, entry.ID)
	}
	return nil
}
