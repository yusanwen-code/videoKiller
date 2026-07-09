// 文件: app.go
// 职责: 定义App结构体

package api

import (
	"context"
	"video-deduper/internal/interfaces"
)

// App Wails应用结构体
type App struct {
	ctx              context.Context
	scanService      interfaces.ScanService
	dedupService     interfaces.DedupService
	recommendService interfaces.RecommendService
	settingsService  interfaces.SettingsService
}
