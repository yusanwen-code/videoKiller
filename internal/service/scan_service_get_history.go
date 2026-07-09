// 文件: scan_service_get_history.go
// 职责: ScanService.GetHistory方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetHistory 获取扫描历史
func (s *scanService) GetHistory(ctx context.Context) ([]models.ScanRecord, error) {
	return s.scanRecordRepo.ListAll(ctx)
}
