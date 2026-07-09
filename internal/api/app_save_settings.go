// 文件: app_save_settings.go
// 职责: App.SaveSettings方法

package api

import (
	"video-deduper/internal/models"
)

// SaveSettings 保存应用设置
func (a *App) SaveSettings(settings *models.Settings) error {
	return a.settingsService.Save(a.ctx, settings)
}
