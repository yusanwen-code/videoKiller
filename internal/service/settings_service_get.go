// 文件: settings_service_get.go
// 职责: SettingsService.Get方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// Get 获取应用设置
func (s *settingsService) Get(ctx context.Context) (*models.Settings, error) {
	var settings models.Settings
	if err := s.db.WithContext(ctx).First(&settings).Error; err != nil {
		return nil, err
	}
	return &settings, nil
}
