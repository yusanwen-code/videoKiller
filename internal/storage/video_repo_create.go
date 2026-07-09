// 文件: video_repo_create.go
// 职责: VideoRepository.Create方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Create 创建视频记录
func (r *videoRepository) Create(ctx context.Context, video *models.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}
