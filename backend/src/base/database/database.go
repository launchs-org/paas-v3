// Package database は、PostgreSQL への接続(GORM)を作る。
package database

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open は、接続して、すぐ使えるか確かめる。SQL をログに出さない(値に秘密が含まれるため)。
func Open(databaseURL string) (*gorm.DB, error) {
	database, openError := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
		NowFunc:        func() time.Time { return time.Now().UTC() },
	})
	if openError != nil {
		return nil, fmt.Errorf("DB に接続できません: %w", openError)
	}
	sqlDatabase, sqlError := database.DB()
	if sqlError != nil {
		return nil, fmt.Errorf("DB の接続を取り出せません: %w", sqlError)
	}
	sqlDatabase.SetMaxOpenConns(20)
	sqlDatabase.SetConnMaxLifetime(30 * time.Minute)
	if pingError := sqlDatabase.Ping(); pingError != nil {
		return nil, fmt.Errorf("DB に接続できません: %w", pingError)
	}
	return database, nil
}
