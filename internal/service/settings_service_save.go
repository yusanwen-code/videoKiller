// 文件: settings_service_save.go
// 职责: SettingsService.Save方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// Save 保存应用设置
func (s *settingsService) Save(ctx context.Context, settings *models.Settings) error {
	return s.db.WithContext(ctx).Save(settings).Error
}
