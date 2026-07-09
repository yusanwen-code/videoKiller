// 文件: video_repo_find_deleted.go
// 职责: VideoRepository.FindDeleted方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindDeleted 查找所有已删除视频
func (r *videoRepository) FindDeleted(ctx context.Context) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.WithContext(ctx).Where("status = ?", "deleted").Find(&videos).Error
	return videos, err
}
