// 文件: new_app.go
// 职责: App构造函数

package api

import (
	"video-deduper/internal/interfaces"
)

// NewApp 创建App实例
func NewApp(
	scanService interfaces.ScanService,
	dedupService interfaces.DedupService,
	recommendService interfaces.RecommendService,
	settingsService interfaces.SettingsService,
) *App {
	return &App{
		scanService:      scanService,
		dedupService:     dedupService,
		recommendService: recommendService,
		settingsService:  settingsService,
	}
}
