// 文件: app_get_storage_stats.go
// 职责: App.GetStorageStats方法

package api

import (
	"video-deduper/internal/models"
)

// GetStorageStats 获取存储统计
func (a *App) GetStorageStats() (*models.StorageStats, error) {
	return a.scanService.GetStorageStats(a.ctx)
}
