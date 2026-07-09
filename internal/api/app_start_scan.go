// 文件: app_start_scan.go
// 职责: App.StartScan方法

package api

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"video-deduper/internal/interfaces"
)

// StartScan 开始扫描目录
func (a *App) StartScan(path string, recursive bool) error {
	go func() {
		progressChan := make(chan interfaces.ScanProgress, 100)
		defer close(progressChan)

		err := a.scanService.ScanDirectory(a.ctx, path, recursive, progressChan)
		if err != nil {
			application.Get().Events.Emit(&application.WailsEvent{Name: "scan:error", Data: err.Error()})
			return
		}

		for progress := range progressChan {
			application.Get().Events.Emit(&application.WailsEvent{Name: "scan:progress", Data: progress})
		}

		application.Get().Events.Emit(&application.WailsEvent{Name: "scan:complete", Data: nil})
	}()

	return nil
}
