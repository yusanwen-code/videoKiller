// 文件: app_on_startup.go
// 职责: App.OnStartup方法

package api

import "context"

// OnStartup Wails启动时调用
func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx
}
