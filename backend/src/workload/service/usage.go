package service

import (
	"context"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// Usage は、直前の length の間の、CPU とメモリの使用量を返す。
func (svc *WorkloadService) Usage(ctx context.Context, userID string, projectID string, workloadID string, length time.Duration) (runtime.Usage, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return runtime.Usage{}, loadError
	}
	usage, usageError := svc.runtime.WorkloadUsage(ctx, workload.ID, svc.clock().Add(-length))
	if usageError != nil {
		return runtime.Usage{}, runtime.ToAppError(usageError)
	}
	if usage.Points == nil {
		usage.Points = []runtime.UsagePoint{} // 画面が、null を見なくて済むように
	}
	return usage, nil
}
