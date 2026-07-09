// 文件: scan_service_delete_videos.go
// 职责: ScanService.DeleteVideos方法

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"video-deduper/internal/models"
	"video-deduper/internal/utils"
)

// DeleteVideos 删除指定视频（移动到视频同级目录的回收站）
func (s *scanService) DeleteVideos(ctx context.Context, videoIDs []int64) (*models.DeleteResult, error) {
	result := &models.DeleteResult{}

	for _, id := range videoIDs {
		video, err := s.videoRepo.GetByID(ctx, id)
		if err != nil {
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		trashDir := filepath.Join(filepath.Dir(video.FilePath), utils.TrashDirName)
		if err := os.MkdirAll(trashDir, 0755); err != nil {
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		trashPath := uniqueTrashPath(trashDir, video.FileName)
		if err := os.Rename(video.FilePath, trashPath); err != nil {
			result.FailedCount++
			result.FailedVideos = append(result.FailedVideos, id)
			continue
		}

		video.FilePath = trashPath
		video.Status = "deleted"
		if err := s.videoRepo.Update(ctx, video); err != nil {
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

func uniqueTrashPath(trashDir, fileName string) string {
	trashPath := filepath.Join(trashDir, fileName)
	if _, err := os.Stat(trashPath); os.IsNotExist(err) {
		return trashPath
	}
	ext := filepath.Ext(fileName)
	base := fileName[:len(fileName)-len(ext)]
	for i := 1; ; i++ {
		candidate := filepath.Join(trashDir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
