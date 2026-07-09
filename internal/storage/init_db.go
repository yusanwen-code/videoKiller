// 文件: init_db.go
// 职责: 初始化数据库连接

package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDBWithPath 初始化SQLite数据库连接并执行迁移
func InitDBWithPath(dbPath string) (*gorm.DB, error) {
	if dbPath == "" {
		dbPath = "video-deduper.db"
	}

	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create db directory: %w", err)
		}
	}

	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := autoMigrate(gormDB); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := createIndexes(gormDB); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	if err := ensureDefaultSettings(gormDB); err != nil {
		return nil, fmt.Errorf("failed to ensure default settings: %w", err)
	}

	db = gormDB
	return gormDB, nil
}
