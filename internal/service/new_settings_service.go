// 文件: new_settings_service.go
// 职责: SettingsService构造函数

package service

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewSettingsService 创建设置服务实例
func NewSettingsService(gormDB *gorm.DB) interfaces.SettingsService {
	return &settingsService{db: gormDB}
}
