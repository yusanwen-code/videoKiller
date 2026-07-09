// 文件: scan_service_delete_videos.go
// 职责: ScanService.DeleteVideos方法

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"video-deduper/internal/models"
)

// DeleteVideos 删除指定视频（移动到回收站目录）
func (s *scanService) DeleteVideos(ctx context.Context, videoIDs []int64) (*models.DeleteResult, error) {
	result := &models.DeleteResult{}
	trashDir := ".video-deduper-trash"
	if err := os.MkdirAll(trashDir, 0755); err != nil {
		return result, fmt.Errorf("failed to create trash dir: %w", err)
	}

	for _, id := range videoIDs {
		video, err := s.videoRepo.GetByID(ctx, id)
		if err != nil {
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		trashPath := filepath.Join(trashDir, fmt.Sprintf("%d_%s", video.ID, video.FileName))
		if err := os.Rename(video.FilePath, trashPath); err != nil {
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		if err := s.videoRepo.Delete(ctx, id); err != nil {
			_ = os.Rename(trashPath, video.FilePath)
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		result.DeletedCount++
		result.DeletedSize += video.FileSize
	}

	return result, nil
}
