// 文件: app_get_settings.go
// 职责: App.GetSettings方法

package api

import (
	"video-deduper/internal/models"
)

// GetSettings 获取应用设置
func (a *App) GetSettings() (*models.Settings, error) {
	return a.settingsService.Get(a.ctx)
}
