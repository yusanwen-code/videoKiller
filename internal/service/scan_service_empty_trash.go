// 文件: scan_service_empty_trash.go
// 职责: ScanService.EmptyTrash方法

package service

import (
	"context"
	"os"
)

// EmptyTrash 清空所有回收站（永久删除）
func (s *scanService) EmptyTrash(ctx context.Context) error {
	deletedVideos, err := s.videoRepo.FindDeleted(ctx)
	if err != nil {
		return err
	}

	for _, video := range deletedVideos {
		_ = os.Remove(video.FilePath)
		_ = s.videoRepo.Delete(ctx, video.ID)
	}
	return nil
}
