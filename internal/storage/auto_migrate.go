// 文件: auto_migrate.go
// 职责: 自动迁移数据库表结构

package storage

import (
	"video-deduper/internal/models"
	"gorm.io/gorm"
)

// autoMigrate 自动迁移所有实体表
func autoMigrate(gormDB *gorm.DB) error {
	return gormDB.AutoMigrate(
		&models.Video{},
		&models.VideoFingerprint{},
		&models.DuplicateGroup{},
		&models.DuplicateGroupItem{},
		&models.ScanRecord{},
		&models.Settings{},
	)
}
