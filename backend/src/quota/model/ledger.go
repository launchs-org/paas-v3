package model

import (
	"context"
	"errors"
)

// ErrNotInLedger は、台帳か Spec の控えが無いとき。
var ErrNotInLedger = errors.New("台帳にありません")

// ProjectEntry は、台帳に書くプロジェクト 1 件。
type ProjectEntry struct {
	// ID と UserID と Name は、プロジェクトの ID、持ち主、名前。
	ID     string
	UserID string
	Name   string
}

// WorkloadEntry は、台帳に書くワークロード 1 件(上限の集計と持ち主の確認に使う)。
type WorkloadEntry struct {
	// ID は、runtime の ID。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	// CPUMillis と MemoryMB は 1 台分、Count は台数。
	CPUMillis int
	MemoryMB  int
	Count     int
}

// VolumeEntry は、台帳に書くボリューム 1 件。
type VolumeEntry struct {
	// ID は、runtime の ID。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	SizeMB    int
	Shared    bool
}

// Ledger は、利用者の上限の行をロックしている間だけ使える、台帳への書き込み口。
// 使用量は、ロックを取った時点のもので、この中で足した分は含まない。呼ぶ側が、足す前に判断を済ませる。
type Ledger interface {
	// Limits と Usage は、今の上限と使用量。
	Limits() Limits
	Usage() Usage
	// AddProject 以下は、台帳への追加と更新と削除。
	AddProject(ctx context.Context, entry ProjectEntry) error
	AddWorkload(ctx context.Context, entry WorkloadEntry) error
	SetWorkloadShape(ctx context.Context, workloadID string, cpuMillis int, memoryMB int, count int) error
	DeleteWorkload(ctx context.Context, workloadID string) error
	// Workload は、ロックを取った後の最新の台帳の 1 件(なければ ErrNotInLedger)。ロックの前に読んだ値は古いことがあるため、変えるときはこれを読み直す。
	Workload(ctx context.Context, workloadID string) (WorkloadEntry, error)
	// SaveSpec と LoadSpec は、送った Spec(暗号化したもの)の控えを、同じトランザクションで書く、読む。
	SaveSpec(ctx context.Context, workloadID string, version int, ciphertext []byte) error
	LoadSpec(ctx context.Context, workloadID string, version int) ([]byte, error)
	// AttachSpec は、ワークロードに spec を結び付ける(SpecID が空なら、spec も作る)。
	AttachSpec(ctx context.Context, link SpecLink) error
	// StopFollowing は、ワークロードを、spec の新しい版に自動で入れ替えないようにする(古い版に戻したとき)。
	StopFollowing(ctx context.Context, workloadID string) error
	AddVolume(ctx context.Context, entry VolumeEntry) error
	SetVolumeSize(ctx context.Context, volumeID string, sizeMB int) error
	DeleteVolume(ctx context.Context, volumeID string) error
	// Volume は、ロックを取った後の最新のボリュームの台帳の 1 件(なければ ErrNotInLedger)。
	Volume(ctx context.Context, volumeID string) (VolumeEntry, error)
}

// Gate は、利用者の上限の行をロックして、その間に処理を行わせる(同時の作成で上限を超えないため)。
// 処理が失敗したら、台帳への書き込みは取り消す。
type Gate interface {
	WithLock(ctx context.Context, userID string, work func(ledger Ledger) error) error
}
