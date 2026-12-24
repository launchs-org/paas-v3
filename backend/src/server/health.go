package server

import (
	"context"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// RuntimeHealth は、runtime が動いているかを確かめる口(runtime.Client が満たす)。
type RuntimeHealth interface {
	Healthy(ctx context.Context) error
}

// DependencyHealth は、DB と runtime の両方につながるかを確かめる。
type DependencyHealth struct {
	// database は、DB の接続。
	database *gorm.DB
	// runtime は、runtime への確認。
	runtime RuntimeHealth
}

// NewDependencyHealth は、確認を作る。
func NewDependencyHealth(database *gorm.DB, runtime RuntimeHealth) *DependencyHealth {
	return &DependencyHealth{database: database, runtime: runtime}
}

// Check は、DB と runtime につながるかを確かめる。つながらなければ 503。
func (health *DependencyHealth) Check(ctx context.Context) error {
	sqlDatabase, sqlError := health.database.DB()
	if sqlError != nil {
		return apperror.New(503, "database_unavailable", "DB につながりません").WithCause(sqlError)
	}
	if pingError := sqlDatabase.PingContext(ctx); pingError != nil {
		return apperror.New(503, "database_unavailable", "DB につながりません").WithCause(pingError)
	}
	if runtimeError := health.runtime.Healthy(ctx); runtimeError != nil {
		return apperror.New(503, "runtime_unavailable", "アプリを動かす基盤につながりません").WithCause(runtimeError)
	}
	return nil
}
