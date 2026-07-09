// 文件: app_find_duplicates.go
// 职责: App.FindDuplicates方法

package api

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// FindDuplicates 查找重复视频
func (a *App) FindDuplicates() error {
	go func() {
		progressChan := make(chan string, 100)
		defer close(progressChan)

		err := a.dedupService.FindDuplicates(a.ctx, progressChan)
		if err != nil {
			application.Get().Events.Emit(&application.WailsEvent{Name: "dedup:error", Data: err.Error()})
			return
		}

		for progress := range progressChan {
			application.Get().Events.Emit(&application.WailsEvent{Name: "dedup:progress", Data: progress})
		}

		application.Get().Events.Emit(&application.WailsEvent{Name: "dedup:complete", Data: nil})
	}()

	return nil
}
