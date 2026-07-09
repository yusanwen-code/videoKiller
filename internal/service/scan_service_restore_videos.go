// 文件: scan_service_restore_videos.go
// 职责: ScanService.RestoreVideos方法

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"video-deduper/internal/utils"
)

// RestoreVideos 从回收站恢复指定视频
func (s *scanService) RestoreVideos(ctx context.Context, videoIDs []int64) error {
	for _, id := range videoIDs {
		video, err := s.videoRepo.GetByID(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to get video %d: %w", id, err)
		}
		if video.Status != "deleted" {
			continue
		}

		trashDir := filepath.Dir(video.FilePath)
		originalDir := strings.TrimSuffix(trashDir, string(os.PathSeparator)+utils.TrashDirName)
		originalPath := filepath.Join(originalDir, video.FileName)

		originalPath = uniqueOriginalPath(originalPath)

		if err := os.Rename(video.FilePath, originalPath); err != nil {
			return fmt.Errorf("failed to restore video %d: %w", id, err)
		}

		video.FilePath = originalPath
		video.Status = "active"
		if err := s.videoRepo.Update(ctx, video); err != nil {
			_ = os.Rename(originalPath, video.FilePath)
			return fmt.Errorf("failed to update video %d: %w", id, err)
		}
	}
	return nil
}

func uniqueOriginalPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	dir := filepath.Dir(path)
	fileName := filepath.Base(path)
	ext := filepath.Ext(fileName)
	base := fileName[:len(fileName)-len(ext)]
	for i := 1; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s_restored_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
