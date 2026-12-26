package service

import (
	"context"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/volume/repository"
)

// Create は、ボリュームを作る。容量は MB で受け、1024 の倍数だけを通す。
func (svc *VolumeService) Create(ctx context.Context, userID string, projectID string, input CreateInput) (View, error) {
	name, sizeMB, shared := input.Name, input.SizeMB, input.Shared
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	if nameError := validName(name); nameError != nil {
		return View{}, nameError
	}
	if sizeError := ValidateSizeMB(sizeMB); sizeError != nil {
		return View{}, sizeError
	}
	var created runtime.Volume
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		if limitError := ledger.Limits().CheckVolume(ledger.Usage(), sizeMB); limitError != nil {
			return limitError
		}
		volume, createError := svc.runtime.CreateVolume(ctx, project.TenantID, runtime.CreateVolumeRequest{Name: name, SizeGiB: sizeMB / mbPerGiB, Shared: shared})
		if createError != nil {
			return createError
		}
		created = volume
		entry := quotamodel.VolumeEntry{ID: volume.ID, ProjectID: project.ID, UserID: userID, Name: name, SizeMB: sizeMB, Shared: shared}
		if addError := ledger.AddVolume(ctx, entry); addError != nil {
			_ = svc.runtime.DeleteVolume(ctx, volume.ID) // 取り消しの失敗は、打つ手が無い(元のエラーを返す)
			return addError
		}
		return nil
	})
	if lockError != nil {
		return View{}, convert(lockError)
	}
	return toView(created, sizeMB, nil), nil
}

// List は、プロジェクトのボリュームを、つないでいるワークロードつきで返す。
func (svc *VolumeService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	entries, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	volumes, volumesError := svc.runtime.ListVolumes(ctx, project.TenantID)
	if volumesError != nil {
		return nil, runtime.ToAppError(volumesError)
	}
	workloads, workloadsError := svc.workloads.List(ctx, userID, projectID)
	if workloadsError != nil {
		return nil, workloadsError
	}
	byID := map[string]runtime.Volume{}
	for _, volume := range volumes {
		byID[volume.ID] = volume
	}
	views := make([]View, 0, len(entries))
	for _, entry := range entries {
		if volume, found := byID[entry.ID]; found {
			views = append(views, toView(volume, entry.SizeMB, workloads))
		} else if _, getError := svc.runtime.GetVolume(ctx, entry.ID); runtime.IsStatus(getError, 404) {
			// runtime が無いとはっきり答えたものだけ台帳から消す(消えたものが上限を使い続けないように)。通信の失敗では消さない。
			_ = svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error { // 失敗は、次の読み込みでやり直す
				return ledger.DeleteVolume(ctx, entry.ID)
			})
		}
	}
	return views, nil
}

// find は、プロジェクトと台帳のボリュームを確かめる。他のプロジェクトのものは 404。
func (svc *VolumeService) find(ctx context.Context, userID string, projectID string, volumeID string) (repository.Entry, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return repository.Entry{}, projectError
	}
	entry, findError := svc.store.Find(ctx, project.ID, volumeID)
	if errors.Is(findError, repository.ErrNotFound) {
		return repository.Entry{}, apperror.NotFound()
	}
	if findError != nil {
		return repository.Entry{}, apperror.Internal(findError)
	}
	return entry, nil
}

// Resize は、容量を増やす(減らせない)。
func (svc *VolumeService) Resize(ctx context.Context, userID string, projectID string, volumeID string, sizeMB int) (View, error) {
	entry, findError := svc.find(ctx, userID, projectID, volumeID)
	if findError != nil {
		return View{}, findError
	}
	if sizeError := ValidateSizeMB(sizeMB); sizeError != nil {
		return View{}, sizeError
	}
	var resized runtime.Volume
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		// ロックの前に読んだ容量は古いことがあるので、ここで読み直して比べる。
		current, currentError := ledger.Volume(ctx, entry.ID)
		if currentError != nil {
			return apperror.NotFound()
		}
		if sizeMB <= current.SizeMB {
			return apperror.InvalidRequest("容量は今より大きくしてください(減らせません)")
		}
		if limitError := ledger.Limits().CheckResize(ledger.Usage(), current.SizeMB, sizeMB); limitError != nil {
			return limitError
		}
		volume, resizeError := svc.runtime.ResizeVolume(ctx, entry.ID, sizeMB/mbPerGiB)
		if resizeError != nil {
			return resizeError
		}
		resized = volume
		return ledger.SetVolumeSize(ctx, entry.ID, sizeMB)
	})
	if lockError != nil {
		return View{}, convert(lockError)
	}
	return toView(resized, sizeMB, nil), nil
}

// Delete は、ボリュームを消す。データも消える。つないだままの場合は、runtime が 409 にする。
func (svc *VolumeService) Delete(ctx context.Context, userID string, projectID string, volumeID string) error {
	entry, findError := svc.find(ctx, userID, projectID, volumeID)
	if findError != nil {
		return findError
	}
	if deleteError := svc.runtime.DeleteVolume(ctx, entry.ID); deleteError != nil && !runtime.IsStatus(deleteError, 404) {
		return runtime.ToAppError(deleteError)
	}
	// 消え終わるまでは台帳に残して、画面に「削除中」を出す(もう無ければ、ここで消す)。
	if _, getError := svc.runtime.GetVolume(ctx, entry.ID); !runtime.IsStatus(getError, 404) {
		return nil
	}
	lockError := svc.gate.WithLock(ctx, userID, func(ledger quotamodel.Ledger) error {
		return ledger.DeleteVolume(ctx, entry.ID)
	})
	return convert(lockError)
}

// Mount は、ボリュームをワークロードにつなぐ(新しい版として反映される)。
func (svc *VolumeService) Mount(ctx context.Context, userID string, projectID string, workloadID string, mount runtime.Mount) error {
	if nameError := validName(mount.Volume); nameError != nil {
		return nameError
	}
	if pathError := validateMountPath(mount.Path); pathError != nil {
		return pathError
	}
	_, mutateError := svc.workloads.Mutate(ctx, userID, projectID, workloadID, func(spec *runtime.SpecInput) error {
		for _, existing := range spec.Mounts {
			if existing.Volume == mount.Volume || existing.Path == mount.Path {
				return apperror.Conflict("already_mounted", "そのボリュームか場所は、すでにつないでいます")
			}
		}
		spec.Mounts = append(spec.Mounts, mount)
		return nil
	})
	return mutateError
}

// Unmount は、ボリュームをワークロードから外す(データは残る)。
func (svc *VolumeService) Unmount(ctx context.Context, userID string, projectID string, workloadID string, volumeName string) error {
	_, mutateError := svc.workloads.Mutate(ctx, userID, projectID, workloadID, func(spec *runtime.SpecInput) error {
		kept := make([]runtime.Mount, 0, len(spec.Mounts))
		for _, existing := range spec.Mounts {
			if existing.Volume != volumeName {
				kept = append(kept, existing)
			}
		}
		if len(kept) == len(spec.Mounts) {
			return apperror.NotFound()
		}
		spec.Mounts = kept
		return nil
	})
	return mutateError
}
