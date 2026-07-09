// 文件: scan_service_get_storage_stats.go
// 职责: ScanService.GetStorageStats方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetStorageStats 获取存储统计（占位实现）
func (s *scanService) GetStorageStats(ctx context.Context) (*models.StorageStats, error) {
	count, err := s.videoRepo.Count(ctx)
	if err != nil {
		return nil, err
	}
	return &models.StorageStats{
		TotalVideos: count,
	}, nil
}
