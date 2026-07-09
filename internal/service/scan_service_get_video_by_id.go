// 文件: scan_service_get_video_by_id.go
// 职责: ScanService.GetVideoByID方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetVideoByID 按ID获取视频
func (s *scanService) GetVideoByID(ctx context.Context, id int64) (*models.Video, error) {
	return s.videoRepo.GetByID(ctx, id)
}
