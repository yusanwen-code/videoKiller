// 文件: ensure_default_settings.go
// 职责: 确保默认设置记录存在

package storage

import (
	"video-deduper/internal/models"
	"gorm.io/gorm"
)

// ensureDefaultSettings 如果settings表为空，则插入默认设置
func ensureDefaultSettings(gormDB *gorm.DB) error {
	var count int64
	if err := gormDB.Model(&models.Settings{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return gormDB.Create(&models.Settings{
		PhashThreshold:    0.9,
		DurationTolerance: 0.1,
		FileSizeTolerance: 0.2,
		MaxFramesPerVideo: 10,
		ScanConcurrency:   4,
	}).Error
}
