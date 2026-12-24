// Package migration は、番号付きの SQL を持ち、DB に順に適用する。
package migration

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"

	"gorm.io/gorm"
)

//go:embed *.sql
var files embed.FS

// advisoryLockKey は、マイグレーションが同時に 2 つ動かないようにするためのロックの番号。
const advisoryLockKey = 7340011

// Up は、まだ適用していない SQL を、番号の順に 1 つずつ(それぞれトランザクションの中で)適用する。
func Up(ctx context.Context, database *gorm.DB) error {
	return database.WithContext(ctx).Connection(func(shared *gorm.DB) error {
		// 同じ接続の上で、文ごとに新しい状態から始める(前の文の条件を引きずらないため)。
		connection := shared.Session(&gorm.Session{NewDB: true})
		if lockError := connection.Exec("SELECT pg_advisory_lock(?)", advisoryLockKey).Error; lockError != nil {
			return fmt.Errorf("マイグレーションのロックを取れません: %w", lockError)
		}
		defer connection.Exec("SELECT pg_advisory_unlock(?)", advisoryLockKey)
		createError := connection.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`).Error
		if createError != nil {
			return fmt.Errorf("マイグレーションの記録を作れません: %w", createError)
		}
		names, listError := fs.Glob(files, "*.sql")
		if listError != nil {
			return fmt.Errorf("マイグレーションを読めません: %w", listError)
		}
		sort.Strings(names)
		for _, name := range names {
			if applyError := apply(connection, name); applyError != nil {
				return applyError
			}
		}
		return nil
	})
}

// apply は、SQL 1 つを、未適用なら適用して記録する。
func apply(connection *gorm.DB, name string) error {
	connection = connection.Session(&gorm.Session{NewDB: true})
	var applied int64
	if countError := connection.Table("schema_migrations").Where("name = ?", name).Count(&applied).Error; countError != nil {
		return fmt.Errorf("適用の記録を読めません: %w", countError)
	}
	if applied > 0 {
		return nil
	}
	content, readError := files.ReadFile(name)
	if readError != nil {
		return fmt.Errorf("%s を読めません: %w", name, readError)
	}
	return connection.Transaction(func(transaction *gorm.DB) error {
		if execError := transaction.Exec(string(content)).Error; execError != nil {
			return fmt.Errorf("%s を適用できません: %w", name, execError)
		}
		if recordError := transaction.Exec("INSERT INTO schema_migrations (name) VALUES (?)", name).Error; recordError != nil {
			return fmt.Errorf("%s の適用を記録できません: %w", name, recordError)
		}
		return nil
	})
}
