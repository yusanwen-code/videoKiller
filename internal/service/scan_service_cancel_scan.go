// 文件: scan_service_cancel_scan.go
// 职责: ScanService.CancelScan方法

package service

// CancelScan 取消当前扫描
func (s *scanService) CancelScan() error {
	if s.cancelFn != nil {
		s.cancelFn()
	}
	return nil
}
