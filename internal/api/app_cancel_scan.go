// 文件: app_cancel_scan.go
// 职责: App.CancelScan方法

package api

// CancelScan 取消当前扫描
func (a *App) CancelScan() error {
	return a.scanService.CancelScan()
}
