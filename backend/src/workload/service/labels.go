package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/workload/model"
)

// SetLabels は、利用者のラベルを置き換える。コンテナは入れ替わらない。
func (svc *WorkloadService) SetLabels(ctx context.Context, userID string, projectID string, workloadID string, names []string) (View, error) {
	labels, labelError := model.NormalizeLabels(names)
	if labelError != nil {
		return View{}, apperror.InvalidRequest(labelError.Error())
	}
	project, entry, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	if loadError != nil {
		return View{}, loadError
	}
	if saveError := svc.store.SetLabels(ctx, entry.ID, labels); saveError != nil {
		return View{}, apperror.Internal(saveError)
	}
	return svc.view(ctx, project, workload)
}
