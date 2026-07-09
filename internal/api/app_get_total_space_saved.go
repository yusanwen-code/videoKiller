// 文件: app_get_total_space_saved.go
// 职责: App.GetTotalSpaceSaved方法

package api

// GetTotalSpaceSaved 获取可释放总空间
func (a *App) GetTotalSpaceSaved() (int64, error) {
	return a.recommendService.GetTotalSpaceSaved(a.ctx)
}
