// Package repository は、公開 URL の名前(host)の控え(public_hosts)を扱う。
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ErrHostTaken は、host を他で使っているとき。
var ErrHostTaken = errors.New("この名前はすでに使われています")

// HostRepository は、public_hosts テーブルを扱う。
type HostRepository struct {
	// database は、GORM の接続。clock は、今の時刻。
	database *gorm.DB
	clock    func() time.Time
}

// NewHostRepository は、リポジトリを作る。
func NewHostRepository(database *gorm.DB, clock func() time.Time) *HostRepository {
	return &HostRepository{database: database, clock: clock}
}

// Claim は、host を、プロジェクトのものとして控える。同じプロジェクトがすでに持っていれば、そのまま成功する。他が持っていれば ErrHostTaken。
// 新しく控えたときだけ true を返す(失敗したときに、控えを戻すかの判断に使う)。
func (repo *HostRepository) Claim(ctx context.Context, host string, projectID string) (bool, error) {
	result := repo.database.WithContext(ctx).Exec("INSERT INTO public_hosts (host, project_id, created_at) VALUES (?, ?, ?) ON CONFLICT (host) DO NOTHING", host, projectID, repo.clock())
	if result.Error != nil {
		return false, fmt.Errorf("host を控えられません: %w", result.Error)
	}
	if result.RowsAffected == 1 {
		return true, nil
	}
	var owner string
	if findError := repo.database.WithContext(ctx).Raw("SELECT project_id FROM public_hosts WHERE host = ?", host).Row().Scan(&owner); findError != nil {
		return false, fmt.Errorf("host の持ち主を読めません: %w", findError)
	}
	if owner != projectID {
		return false, ErrHostTaken
	}
	return false, nil
}

// Taken は、host を、どこかのプロジェクトが使っているかを返す。
func (repo *HostRepository) Taken(ctx context.Context, host string) (bool, error) {
	var count int64
	if countError := repo.database.WithContext(ctx).Table("public_hosts").Where("host = ?", host).Count(&count).Error; countError != nil {
		return false, fmt.Errorf("host を調べられません: %w", countError)
	}
	return count > 0, nil
}

// Release は、host の控えを消す。
func (repo *HostRepository) Release(ctx context.Context, host string) error {
	if execError := repo.database.WithContext(ctx).Exec("DELETE FROM public_hosts WHERE host = ?", host).Error; execError != nil {
		return fmt.Errorf("host の控えを消せません: %w", execError)
	}
	return nil
}
