// Package service は、プロジェクトの作成、一覧、削除と、作りかけ、消しかけの見回りを組み立てる。
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/project/repository"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotarepo "github.com/launchs-org/paas-v3/src/quota/repository"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// patrolKey は、見回りを 1 つの backend だけが行うためのロックの番号。
const patrolKey = 7340021

// ProjectStore は、プロジェクトの保存先(repository が満たす)。
type ProjectStore interface {
	Find(ctx context.Context, userID string, projectID string) (model.Project, error)
	FindByID(ctx context.Context, projectID string) (model.Project, error)
	List(ctx context.Context, userID string) ([]model.Project, error)
	ListNotActive(ctx context.Context) ([]model.Project, error)
	SetTenant(ctx context.Context, projectID string, tenantID string) error
	Rename(ctx context.Context, userID string, projectID string, name string) error
	SetStatus(ctx context.Context, projectID string, from string, to string) error
	Delete(ctx context.Context, projectID string) error
	RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error
}

// TenantAPI は、プロジェクトが使う runtime の API(runtime.Client が満たす)。
type TenantAPI interface {
	CreateTenant(ctx context.Context, name string, quota runtime.Quota) (runtime.Tenant, error)
	GetTenant(ctx context.Context, tenantID string) (runtime.Tenant, error)
	ListTenants(ctx context.Context) ([]runtime.Tenant, error)
	DeleteTenant(ctx context.Context, tenantID string) error
}

// ImageRecorder は、push したイメージの記録(registry の service が満たす)。
type ImageRecorder interface {
	Record(ctx context.Context) error
}

// ProjectService は、プロジェクトの手順を持つ。
type ProjectService struct {
	// store は、プロジェクトの保存先。
	store ProjectStore
	// gate は、上限の行のロック。
	gate quotamodel.Gate
	// tenants は、runtime の Tenant の API。
	tenants TenantAPI
	// images は、行を消す前に、push したイメージを記録する(レジストリが無ければ nil)。
	images ImageRecorder
}

// NewProjectService は、サービスを作る。
func NewProjectService(store ProjectStore, gate quotamodel.Gate, tenants TenantAPI, images ImageRecorder) *ProjectService {
	return &ProjectService{store: store, gate: gate, tenants: tenants, images: images}
}

// Create は、プロジェクトを作る。上限を確かめて台帳に足した後、runtime に Tenant を頼む。
// 頼む前や頼んだ後に落ちても、見回りが続きから進める。
func (svc *ProjectService) Create(ctx context.Context, userID string, name string) (model.Project, error) {
	validated, nameError := model.ValidateName(name)
	if nameError != nil {
		return model.Project{}, apperror.InvalidRequest(nameError.Error())
	}
	projectID := ids.New()
	var limits quotamodel.Limits
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		limits = ledger.Limits()
		if checkError := limits.CheckProject(ledger.Usage()); checkError != nil {
			return checkError
		}
		return ledger.AddProject(ctx, quotamodel.ProjectEntry{ID: projectID, UserID: userID, Name: validated})
	})
	if lockError != nil {
		if errors.Is(lockError, quotarepo.ErrNameTaken) {
			return model.Project{}, apperror.Conflict("name_taken", "同じ名前のプロジェクトがすでにあります")
		}
		return model.Project{}, svc.wrap(lockError)
	}
	project, findError := svc.store.Find(ctx, userID, projectID)
	if findError != nil {
		return model.Project{}, apperror.Internal(findError)
	}
	if ensureError := svc.ensureTenant(ctx, project, limits); ensureError != nil {
		slog.WarnContext(ctx, "Tenant をすぐには作れませんでした。見回りが続けます", "project_id", projectID, "error", ensureError.Error())
	}
	return svc.Get(ctx, userID, projectID)
}

// wrap は、上限のエラーを 409 に、それ以外を 500 にする。
func (svc *ProjectService) wrap(err error) error {
	if _, ok := apperror.As(err); ok {
		return err
	}
	converted := quotaservice.ToConflict(err)
	if _, ok := apperror.As(converted); ok {
		return converted
	}
	return apperror.Internal(err)
}

// tenantQuota は、利用者の上限から、Tenant の上限(二重の備え)を作る。
func tenantQuota(limits quotamodel.Limits) runtime.Quota {
	cpu := limits.CPUMillis
	memory := limits.MemoryMB
	workloads := limits.Workloads
	volumeGiB := (limits.VolumeTotalMB + 1023) / 1024
	ephemeral := limits.Workloads * 1024
	return runtime.Quota{CPUMillis: &cpu, MemoryMiB: &memory, Workloads: &workloads, VolumeGiB: &volumeGiB, EphemeralStorageMiB: &ephemeral}
}

// ensureTenant は、Tenant がまだ無ければ作って記録する。名前にプロジェクトの ID を使うので、作りかけの Tenant を探せる。
func (svc *ProjectService) ensureTenant(ctx context.Context, project model.Project, limits quotamodel.Limits) error {
	if project.TenantID != "" {
		return nil
	}
	existing, listError := svc.tenants.ListTenants(ctx)
	if listError != nil {
		return fmt.Errorf("Tenant を探せません: %w", listError)
	}
	for _, tenant := range existing {
		if tenant.Name == project.ID {
			return svc.store.SetTenant(ctx, project.ID, tenant.ID)
		}
	}
	tenant, createError := svc.tenants.CreateTenant(ctx, project.ID, tenantQuota(limits))
	if createError != nil {
		return fmt.Errorf("Tenant を作れません: %w", createError)
	}
	return svc.store.SetTenant(ctx, project.ID, tenant.ID)
}

// Get は、プロジェクトを返す。作っている途中で Tenant が ready になっていれば、active にする。
func (svc *ProjectService) Get(ctx context.Context, userID string, projectID string) (model.Project, error) {
	project, findError := svc.store.Find(ctx, userID, projectID)
	if errors.Is(findError, repository.ErrNotFound) {
		return model.Project{}, apperror.NotFound()
	}
	if findError != nil {
		return model.Project{}, apperror.Internal(findError)
	}
	return svc.refresh(ctx, project), nil
}

// refresh は、作っている途中のプロジェクトの Tenant を見て、できていれば active にした結果を返す(失敗しても今の値を返す)。
func (svc *ProjectService) refresh(ctx context.Context, project model.Project) model.Project {
	if project.Status != model.StatusCreating || project.TenantID == "" {
		return project
	}
	tenant, getError := svc.tenants.GetTenant(ctx, project.TenantID)
	if getError != nil || tenant.Status != "ready" {
		return project
	}
	if setError := svc.store.SetStatus(ctx, project.ID, model.StatusCreating, model.StatusActive); setError == nil {
		project.Status = model.StatusActive
	}
	return project
}

// List は、利用者のプロジェクトを返す。
func (svc *ProjectService) List(ctx context.Context, userID string) ([]model.Project, error) {
	projects, listError := svc.store.List(ctx, userID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	for index := range projects {
		projects[index] = svc.refresh(ctx, projects[index])
	}
	return projects, nil
}

// Require は、プロジェクトを返し、使える状態(Tenant ができていて、消している途中でない)でなければ 409 にする。
// 他人のプロジェクトは 404(有無を区別させない)。中のものを操作する API が、最初に呼ぶ。
func (svc *ProjectService) Require(ctx context.Context, userID string, projectID string) (model.Project, error) {
	project, getError := svc.Get(ctx, userID, projectID)
	if getError != nil {
		return model.Project{}, getError
	}
	switch project.Status {
	case model.StatusDeleting:
		return model.Project{}, apperror.Conflict("deleting", "このプロジェクトは削除中です")
	case model.StatusCreating:
		return model.Project{}, apperror.Conflict("project_preparing", "プロジェクトを準備しています。少し待ってからやり直してください")
	default:
		return project, nil
	}
}

// Rename は、プロジェクトの名前を変える。消している途中のものは変えられない(409)。
func (svc *ProjectService) Rename(ctx context.Context, userID string, projectID string, name string) (model.Project, error) {
	validated, nameError := model.ValidateName(name)
	if nameError != nil {
		return model.Project{}, apperror.InvalidRequest(nameError.Error())
	}
	project, getError := svc.Get(ctx, userID, projectID)
	if getError != nil {
		return model.Project{}, getError
	}
	if project.Status == model.StatusDeleting {
		return model.Project{}, apperror.Conflict("deleting", "このプロジェクトは削除中です")
	}
	renameError := svc.store.Rename(ctx, userID, project.ID, validated)
	if errors.Is(renameError, repository.ErrNameTaken) {
		return model.Project{}, apperror.Conflict("name_taken", "同じ名前のプロジェクトがすでにあります")
	}
	if errors.Is(renameError, repository.ErrNotFound) {
		return model.Project{}, apperror.NotFound()
	}
	if renameError != nil {
		return model.Project{}, apperror.Internal(renameError)
	}
	project.Name = validated
	return project, nil
}

// Delete は、プロジェクトの削除を始める。中身ごと消え、ボリュームのデータも戻らない。終わったら見回りが行を消す。
func (svc *ProjectService) Delete(ctx context.Context, userID string, projectID string) error {
	project, getError := svc.Get(ctx, userID, projectID)
	if getError != nil {
		return getError
	}
	if project.Status == model.StatusDeleting {
		return nil
	}
	if setError := svc.store.SetStatus(ctx, project.ID, project.Status, model.StatusDeleting); setError != nil {
		return apperror.Internal(setError)
	}
	if project.TenantID == "" {
		return nil
	}
	if deleteError := svc.tenants.DeleteTenant(ctx, project.TenantID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		slog.WarnContext(ctx, "Tenant の削除を頼めませんでした。見回りが続けます", "project_id", project.ID, "error", deleteError.Error())
	}
	return nil
}

// Patrol は、作りかけと消しかけのプロジェクトを、1 回分だけ進める。
func (svc *ProjectService) Patrol(ctx context.Context, limitsFor func(ctx context.Context, userID string) (quotamodel.Limits, error)) error {
	return svc.store.RunExclusive(ctx, patrolKey, func(ctx context.Context) error {
		projects, listError := svc.store.ListNotActive(ctx)
		if listError != nil {
			return fmt.Errorf("途中のプロジェクトを読めません: %w", listError)
		}
		for _, project := range projects {
			svc.advance(ctx, project, limitsFor)
		}
		return nil
	})
}

// advance は、途中のプロジェクト 1 つを進める。失敗は、ログに残して次の回に任せる。
func (svc *ProjectService) advance(ctx context.Context, project model.Project, limitsFor func(ctx context.Context, userID string) (quotamodel.Limits, error)) {
	var advanceError error
	switch project.Status {
	case model.StatusCreating:
		limits, limitsError := limitsFor(ctx, project.UserID)
		if limitsError != nil {
			advanceError = limitsError
			break
		}
		if advanceError = svc.ensureTenant(ctx, project, limits); advanceError == nil {
			current, _ := svc.store.FindByID(ctx, project.ID) // 読めなければ、次の回にやり直す
			svc.refresh(ctx, current)
		}
	case model.StatusDeleting:
		advanceError = svc.finishDeleting(ctx, project)
	default:
	}
	if advanceError != nil {
		slog.WarnContext(ctx, "プロジェクトの見回りに失敗しました", "project_id", project.ID, "error", advanceError.Error())
	}
}

// finishDeleting は、消している途中のプロジェクトを進める。Tenant が消え終わったら、行を消す。
func (svc *ProjectService) finishDeleting(ctx context.Context, project model.Project) error {
	if project.TenantID == "" {
		return svc.deleteRow(ctx, project.ID)
	}
	tenant, getError := svc.tenants.GetTenant(ctx, project.TenantID)
	if runtime.IsStatus(getError, 404) {
		return svc.deleteRow(ctx, project.ID)
	}
	if getError != nil {
		return getError
	}
	if tenant.Status != "deleting" {
		return svc.tenants.DeleteTenant(ctx, project.TenantID)
	}
	return nil
}

// deleteRow は、プロジェクトの行を消す。
// 行と一緒に実行の記録が消えると、掃除の手がかりが無くなるので、先に push したイメージを記録する。
// 記録できなくても、イメージが残るだけなので、削除は続ける。
func (svc *ProjectService) deleteRow(ctx context.Context, projectID string) error {
	if svc.images != nil {
		if recordError := svc.images.Record(ctx); recordError != nil {
			slog.WarnContext(ctx, "push したイメージを記録できませんでした", "project_id", projectID, "error", recordError.Error())
		}
	}
	return svc.store.Delete(ctx, projectID)
}

// Run は、見回りを一定の間隔で動かす。ctx が終わるまで戻らない。
func (svc *ProjectService) Run(ctx context.Context, interval time.Duration, limitsFor func(ctx context.Context, userID string) (quotamodel.Limits, error)) {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if patrolError := svc.Patrol(ctx, limitsFor); patrolError != nil {
				slog.WarnContext(ctx, "見回りに失敗しました", "error", patrolError.Error())
			}
			timer.Reset(interval)
		}
	}
}
