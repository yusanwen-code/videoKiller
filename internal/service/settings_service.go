// 文件: settings_service.go
// 职责: 定义settingsService结构体

package service

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// settingsService 设置服务实现
type settingsService struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.SettingsService = (*settingsService)(nil)
