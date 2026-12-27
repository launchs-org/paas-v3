package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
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
	// Changes は、1 つ前の版から何を変えたか(イメージ、CPU、メモリ、環境変数の名前、設定ファイルの場所、ポート、ボリューム)。
	// 環境変数の値と設定ファイルの中身は含めない。最初の版は空。
	Changes []model.Change `json:"changes"`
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
	ascending := slices.Clone(specs)
	slices.SortFunc(ascending, func(left runtime.Spec, right runtime.Spec) int { return left.Version - right.Version })
	snapshots := map[int]model.Snapshot{}
	for _, spec := range ascending {
		snapshots[spec.Version] = svc.snapshotOf(ctx, workload.ID, spec)
	}
	versions := make([]Version, 0, len(specs))
	for _, spec := range specs {
		version := Version{Version: spec.Version, Image: spec.Image, Current: spec.Version == workload.SpecVersion, CreatedAt: spec.CreatedAt, Changes: []model.Change{}}
		if spec.Resources != nil {
			version.CPU = model.MillisToCores(spec.Resources.CPUMillis)
			version.MemoryMB = spec.Resources.MemoryMiB
		}
		if previous, found := previousOf(ascending, spec.Version); found {
			version.Changes = model.DescribeChanges(snapshots[previous.Version], snapshots[spec.Version])
		}
		versions = append(versions, version)
	}
	return versions, nil
}

// previousOf は、昇順に並べた版の中で、指定の版の 1 つ前の版を返す(最初の版なら無い)。
func previousOf(ascending []runtime.Spec, version int) (runtime.Spec, bool) {
	var previous runtime.Spec
	found := false
	for _, spec := range ascending {
		if spec.Version >= version {
			break
		}
		previous, found = spec, true
	}
	return previous, found
}

// snapshotOf は、版を比べるための中身を作る。runtime が返す名前と場所に加え、暗号化して持っている控えが読めれば、値の書きかえも分かるように値を持つ(値は文に出さない)。
func (svc *WorkloadService) snapshotOf(ctx context.Context, workloadID string, spec runtime.Spec) model.Snapshot {
	snapshot := model.Snapshot{Image: spec.Image, Env: map[string]string{}, Files: map[string]string{}}
	if spec.Resources != nil {
		snapshot.CPUMillis, snapshot.MemoryMB = spec.Resources.CPUMillis, spec.Resources.MemoryMiB
	}
	for _, env := range spec.Env {
		snapshot.Env[env.Name] = ""
	}
	for _, file := range spec.Files {
		snapshot.Files[file.Path] = ""
	}
	for _, port := range spec.Ports {
		snapshot.Ports = append(snapshot.Ports, fmt.Sprintf("%s %d/%s", port.Name, port.Port, port.Protocol))
	}
	for _, mount := range spec.Mounts {
		snapshot.Mounts = append(snapshot.Mounts, mount.Volume+"("+mount.Path+")")
	}
	if saved, readable := svc.savedSpec(ctx, workloadID, spec.Version); readable {
		for _, env := range saved.Env {
			snapshot.Env[env.Name] = env.Value
		}
		for _, file := range saved.Files {
			snapshot.Files[file.Path] = file.Content
		}
		snapshot.ValuesKnown = true
	}
	return snapshot
}

// savedSpec は、暗号化して持っている控えの Spec を読む。無い、読めない、のときは false(値の比べを諦めるだけで、エラーにしない)。
func (svc *WorkloadService) savedSpec(ctx context.Context, workloadID string, version int) (runtime.SpecInput, bool) {
	sealed, loadError := svc.store.LoadSpec(ctx, workloadID, version)
	if loadError != nil {
		return runtime.SpecInput{}, false
	}
	plain, openError := svc.box.Open(sealed)
	if openError != nil {
		return runtime.SpecInput{}, false
	}
	var spec runtime.SpecInput
	if json.Unmarshal(plain, &spec) != nil {
		return runtime.SpecInput{}, false
	}
	return spec, true
}

// Rollback は、古い版に戻す。新しい版は作らず、今の版をその番号に向け直す。大きさが変わるので、上限を確かめる。
func (svc *WorkloadService) Rollback(ctx context.Context, userID string, projectID string, workloadID string, version int) (View, error) {
	return svc.rollback(ctx, userID, projectID, workloadID, rollbackTarget{version: version, stopFollowing: true})
}

// Revert は、起動に失敗した自動の入れ替えを戻す。自動の入れ替えは止めない。
func (svc *WorkloadService) Revert(ctx context.Context, userID string, projectID string, workloadID string, version int) error {
	_, err := svc.rollback(ctx, userID, projectID, workloadID, rollbackTarget{version: version})
	return err
}

// State は、runtime のワークロードの今の状態を返す。
func (svc *WorkloadService) State(ctx context.Context, userID string, projectID string, workloadID string) (runtime.Workload, error) {
	_, _, workload, loadError := svc.load(ctx, userID, projectID, workloadID)
	return workload, loadError
}

// rollbackTarget は、戻す版と、spec の自動の入れ替えを止めるか。
type rollbackTarget struct {
	version       int
	stopFollowing bool
}

// rollback は、版を戻す手順。stopFollowing なら、spec の自動の入れ替えも止める。
func (svc *WorkloadService) rollback(ctx context.Context, userID string, projectID string, workloadID string, to rollbackTarget) (View, error) {
	version, stopFollowing := to.version, to.stopFollowing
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
		if stopFollowing {
			if followError := ledger.StopFollowing(ctx, entry.ID); followError != nil {
				return followError
			}
		}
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

// History は、状態の履歴と、終了したコンテナの履歴。
type History struct {
	// Events は、状態の変わり目(新しい順)。
	Events []runtime.WorkloadEvent `json:"events"`
	// Exits は、終了したコンテナ(なぜ、いつ終わったか)。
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
