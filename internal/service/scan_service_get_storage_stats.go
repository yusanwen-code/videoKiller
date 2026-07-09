// 文件: scan_service_get_storage_stats.go
// 职责: ScanService.GetStorageStats方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetStorageStats 获取存储统计
func (s *scanService) GetStorageStats(ctx context.Context) (*models.StorageStats, error) {
	totalVideos, err := s.videoRepo.Count(ctx)
	if err != nil {
		return nil, err
	}

	totalSize, err := s.videoRepo.SumFileSizeByStatus(ctx, "active")
	if err != nil {
		return nil, err
	}

	trashSize, err := s.videoRepo.SumFileSizeByStatus(ctx, "deleted")
	if err != nil {
		return nil, err
	}

	spaceSaved, err := s.duplicateGroupItemRepo.GetTotalSpaceSaved(ctx)
	if err != nil {
		spaceSaved = 0
	}

	groups, err := s.duplicateGroupRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	var duplicateCount int64
	var duplicateSize int64
	for _, group := range groups {
		duplicateCount += int64(group.VideoCount)
		duplicateSize += group.TotalSize
	}

	return &models.StorageStats{
		TotalVideos:    totalVideos,
		TotalSize:      totalSize,
		DuplicateCount: duplicateCount,
		DuplicateSize:  duplicateSize,
		TrashSize:      trashSize,
		SpaceSaved:     spaceSaved,
	}, nil
}
