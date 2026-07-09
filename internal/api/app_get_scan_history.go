// 文件: app_get_scan_history.go
// 职责: App.GetScanHistory方法

package api

import (
	"video-deduper/internal/models"
)

// GetScanHistory 获取扫描历史
func (a *App) GetScanHistory() ([]models.ScanRecord, error) {
	return a.scanService.GetHistory(a.ctx)
}
