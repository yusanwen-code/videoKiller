// 文件: video_repo_update.go
// 职责: VideoRepository.Update方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Update 更新视频记录
func (r *videoRepository) Update(ctx context.Context, video *models.Video) error {
	return r.db.WithContext(ctx).Save(video).Error
}
