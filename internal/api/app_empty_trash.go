// 文件: app_empty_trash.go
// 职责: App.EmptyTrash方法

package api

// EmptyTrash 清空回收站
func (a *App) EmptyTrash() error {
	return a.scanService.EmptyTrash(a.ctx)
}
