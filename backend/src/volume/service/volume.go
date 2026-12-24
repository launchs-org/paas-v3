// Package service は、ボリュームの作成、容量の拡大、削除、ワークロードへのつなぎ外しを組み立てる。
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotarepo "github.com/launchs-org/paas-v3/src/quota/repository"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/volume/repository"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// mbPerGiB は、runtime の Volume が GiB 単位なので、MB を GiB にするための値。
const mbPerGiB = 1024

// VolumeStore は、ボリュームの台帳の読み出し(repository が満たす)。
type VolumeStore interface {
	Find(ctx context.Context, projectID string, volumeID string) (repository.Entry, error)
	List(ctx context.Context, projectID string) ([]repository.Entry, error)
}

// VolumeAPI は、ボリュームが使う runtime の API(runtime.Client が満たす)。
type VolumeAPI interface {
	CreateVolume(ctx context.Context, tenantID string, request runtime.CreateVolumeRequest) (runtime.Volume, error)
	ListVolumes(ctx context.Context, tenantID string) ([]runtime.Volume, error)
	GetVolume(ctx context.Context, volumeID string) (runtime.Volume, error)
	ResizeVolume(ctx context.Context, volumeID string, sizeGiB int) (runtime.Volume, error)
	DeleteVolume(ctx context.Context, volumeID string) error
}

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// WorkloadMutator は、ワークロードの Spec を変える口と、一覧を読む口(workload の service が満たす)。
type WorkloadMutator interface {
	Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (workloadservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]workloadservice.View, error)
}

// VolumeService は、ボリュームの手順を持つ。
type VolumeService struct {
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// runtime は、runtime の API。
	runtime VolumeAPI
	// store は、台帳の読み出し。
	store VolumeStore
	// gate は、上限の行のロック。
	gate quotamodel.Gate
	// workloads は、ワークロードの変更と一覧。
	workloads WorkloadMutator
}

// NewVolumeService は、サービスを作る。
func NewVolumeService(projects ProjectGuard, api VolumeAPI, store VolumeStore, gate quotamodel.Gate, workloads WorkloadMutator) *VolumeService {
	return &VolumeService{projects: projects, runtime: api, store: store, gate: gate, workloads: workloads}
}

// Mounted は、ボリュームをつないでいるワークロード 1 つ。
type Mounted struct {
	// WorkloadID と WorkloadName は、つないでいるワークロード。
	WorkloadID   string `json:"workload_id"`
	WorkloadName string `json:"workload_name"`
	// Path は、コンテナの中のつなぎ先。
	Path string `json:"path"`
	// ReadOnly は、読み取り専用か。
	ReadOnly bool `json:"read_only"`
}

// CreateInput は、ボリュームを作る入力。
type CreateInput struct {
	// Name は、名前。SizeMB は、容量(MB。1024 の倍数)。Shared は、共有か。
	Name   string
	SizeMB int
	Shared bool
}

// View は、画面に出すボリューム 1 つ。
type View struct {
	// ID と Name は、ID と名前。
	ID   string `json:"id"`
	Name string `json:"name"`
	// SizeMB は、容量(MB)。
	SizeMB int `json:"size_mb"`
	// Shared は、共有か(複数のワークロードからつなげる)。
	Shared bool `json:"shared"`
	// Status は、creating、ready、resizing、deleting。Reason は、その理由。
	Status string `json:"status"`
	Reason string `json:"reason"`
	// MountedBy は、つないでいるワークロード。
	MountedBy []Mounted `json:"mounted_by"`
	// CreatedAt は、作った時刻(RFC 3339)。
	CreatedAt string `json:"created_at"`
}

// ValidateSizeMB は、容量(MB)が 1024 の倍数かを確かめる。runtime の Volume は GiB 単位のため。
func ValidateSizeMB(sizeMB int) error {
	if sizeMB < mbPerGiB || sizeMB%mbPerGiB != 0 {
		return apperror.InvalidRequest("容量は 1024 MB(1 GB)の倍数にしてください")
	}
	return nil
}

// convert は、上限のエラーと台帳のエラーと runtime のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	if _, ok := apperror.As(err); ok {
		return err
	}
	if errors.Is(err, quotarepo.ErrNameTaken) {
		return apperror.Conflict("name_taken", "同じ名前のボリュームがすでにあります")
	}
	converted := quotaservice.ToConflict(err)
	if _, ok := apperror.As(converted); ok {
		return converted
	}
	return runtime.ToAppError(err)
}

// toView は、runtime の Volume と台帳の容量(MB)から、画面の形を作る。
func toView(volume runtime.Volume, sizeMB int, workloads []workloadservice.View) View {
	view := View{ID: volume.ID, Name: volume.Name, SizeMB: sizeMB, Shared: volume.Shared, Status: volume.Status, MountedBy: []Mounted{}}
	if volume.Reason != nil {
		view.Reason = *volume.Reason
	}
	view.CreatedAt = volume.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")
	for _, workload := range workloads {
		for _, mount := range workload.Mounts {
			if mount.Volume == volume.Name {
				view.MountedBy = append(view.MountedBy, Mounted{WorkloadID: workload.ID, WorkloadName: workload.Name, Path: mount.Path, ReadOnly: mount.ReadOnly})
			}
		}
	}
	return view
}

// validateMountPath は、つなぎ先が絶対パスかを確かめる(詳しい検査は runtime が行う)。
func validateMountPath(path string) error {
	if !strings.HasPrefix(path, "/") {
		return apperror.InvalidRequest("つなぎ先は / で始まる場所にしてください(例: /data)")
	}
	return nil
}

// validName は、ボリュームの名前の形を確かめる。
func validName(name string) error {
	if nameError := workloadmodel.ValidateName(name); nameError != nil {
		return apperror.InvalidRequest(nameError.Error())
	}
	return nil
}
