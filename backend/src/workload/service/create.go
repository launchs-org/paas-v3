package service

import (
	"context"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotarepo "github.com/launchs-org/paas-v3/src/quota/repository"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	specmodel "github.com/launchs-org/paas-v3/src/spec/model"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// CreateInput は、ワークロードを作る入力。
type CreateInput struct {
	// Name は、名前。
	Name string
	// Spec は、何を動かすか(CPU とメモリは Resources に入れる)。
	Spec runtime.SpecInput
	// Count は、台数(省くと 1)。
	Count int
	// SpecID と SpecVersion は、元にした spec と版。SpecID が空なら、ワークロードの名前で spec を作る。
	SpecID      string
	SpecVersion int
}

// Create は、ワークロードを作る。上限を確かめて、runtime に作り、台帳に足し、送った Spec を保存する。
func (svc *WorkloadService) Create(ctx context.Context, userID string, projectID string, input CreateInput) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	shape, checkError := svc.checkCreateInput(&input)
	if checkError != nil {
		return View{}, checkError
	}
	// 消え終わったのに台帳に残っている同じ名前があれば、先に片づける(名前と上限をふさがないように)。
	if previous, findError := svc.store.FindByName(ctx, project.ID, input.Name); findError == nil {
		if _, getError := svc.runtime.GetWorkload(ctx, previous.ID); runtime.IsStatus(getError, 404) {
			svc.dropMissing(ctx, userID, previous.ID)
		}
	}
	var created runtime.Workload
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		if limitError := ledger.Limits().CheckWorkload(ledger.Usage(), quotamodel.Footprint{CPUMillis: shape.CPUMillis, MemoryMB: shape.MemoryMB, Count: shape.Count}); limitError != nil {
			return limitError
		}
		forceSecret(&input.Spec)
		workloadmodel.DefaultReadiness(&input.Spec)
		sealed, sealError := svc.sealSpec(input.Spec)
		if sealError != nil {
			return sealError
		}
		count := shape.Count
		// 認証情報は、送る写しにだけ足す(保存する控えには入れない)。
		send := input.Spec
		svc.registry.Attach(project.ID, &send)
		workload, createError := svc.runtime.CreateWorkload(ctx, project.TenantID, runtime.CreateWorkloadRequest{Name: input.Name, Type: "long_running", Count: &count, Spec: send})
		if createError != nil {
			return createError
		}
		created = workload
		entry := quotamodel.WorkloadEntry{ID: workload.ID, ProjectID: project.ID, UserID: userID, Name: input.Name, CPUMillis: shape.CPUMillis, MemoryMB: shape.MemoryMB, Count: shape.Count}
		// 台帳と Spec の控えを、同じトランザクションで書く。どちらかが失敗したら、作ったものを取り消す(控えが無い版を残さない)。
		saveError := ledger.AddWorkload(ctx, entry)
		if saveError == nil {
			saveError = ledger.SaveSpec(ctx, workload.ID, workload.SpecVersion, sealed)
		}
		if saveError == nil {
			saveError = svc.attachSpec(ctx, ledger, input, entry, workload.SpecVersion)
		}
		if saveError != nil {
			svc.undoCreate(ctx, workload.ID)
			return saveError
		}
		return nil
	})
	if lockError != nil {
		return View{}, svc.convert(lockError)
	}
	return svc.view(ctx, project, created)
}

// attachSpec は、作ったワークロードに spec を結び付ける。元の spec が無ければ、送った中身からひな形を作る。
func (svc *WorkloadService) attachSpec(ctx context.Context, ledger quotamodel.Ledger, input CreateInput, entry quotamodel.WorkloadEntry, runtimeVersion int) error {
	link := quotamodel.SpecLink{WorkloadID: entry.ID, ProjectID: entry.ProjectID, UserID: entry.UserID, Name: entry.Name,
		SpecID: input.SpecID, SpecVersion: input.SpecVersion, RuntimeVersion: runtimeVersion, Image: input.Spec.Image}
	if link.SpecID == "" {
		sealed, sealError := svc.sealSpec(specmodel.Template(input.Spec))
		if sealError != nil {
			return sealError
		}
		link.Ciphertext, link.SpecVersion = sealed, 1
	}
	return ledger.AttachSpec(ctx, link)
}

// checkCreateInput は、作る入力を確かめて、大きさの既定値を補う。
func (svc *WorkloadService) checkCreateInput(input *CreateInput) (workloadmodel.Shape, error) {
	if nameError := workloadmodel.ValidateName(input.Name); nameError != nil {
		return workloadmodel.Shape{}, apperror.InvalidRequest(nameError.Error())
	}
	if input.Spec.Image == "" {
		return workloadmodel.Shape{}, apperror.InvalidRequest(workloadmodel.ErrImage.Error())
	}
	if input.Spec.Resources == nil {
		input.Spec.Resources = &runtime.Resources{}
	}
	if input.Spec.Resources.CPUMillis == 0 {
		input.Spec.Resources.CPUMillis = workloadmodel.DefaultCPUMillis
	}
	if input.Spec.Resources.MemoryMiB == 0 {
		input.Spec.Resources.MemoryMiB = workloadmodel.DefaultMemoryMB
	}
	shape, shapeError := workloadmodel.NewShape(input.Spec.Resources.CPUMillis, input.Spec.Resources.MemoryMiB, input.Count)
	if shapeError != nil {
		return workloadmodel.Shape{}, apperror.InvalidRequest(shapeError.Error())
	}
	return shape, nil
}

// undoCreate は、台帳に足せなかったとき、runtime に作ったものを消す(台帳に無いものを残さないため)。失敗はログで足りる。
func (svc *WorkloadService) undoCreate(ctx context.Context, workloadID string) {
	_ = svc.runtime.DeleteWorkload(ctx, workloadID) // 取り消しの失敗は、打つ手が無い(元のエラーを返す)
}

// convert は、runtime のエラーと上限のエラーと台帳のエラーを、利用者に返すエラーにする。
func (svc *WorkloadService) convert(err error) error {
	if _, ok := apperror.As(err); ok {
		return err
	}
	if errors.Is(err, quotarepo.ErrNameTaken) {
		return apperror.Conflict("name_taken", "同じ名前がすでにあります")
	}
	converted := quotaservice.ToConflict(err)
	if _, ok := apperror.As(converted); ok {
		return converted
	}
	return runtime.ToAppError(err)
}

// view は、runtime の Workload を、Route を読んで View にする。
func (svc *WorkloadService) view(ctx context.Context, project model.Project, workload runtime.Workload) (View, error) {
	routes, routeError := svc.runtime.ListRoutes(ctx, project.TenantID)
	if routeError != nil {
		return View{}, runtime.ToAppError(routeError)
	}
	return svc.viewOf(ctx, project.ID, workload, routes)
}
