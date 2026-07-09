// 文件: video_repo_find_by_duration_range.go
// 职责: VideoRepository.FindByDurationRange方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindByDurationRange 按时长范围查找视频
func (r *videoRepository) FindByDurationRange(ctx context.Context, min, max float64) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.WithContext(ctx).
		Where("duration BETWEEN ? AND ?", min, max).
		Find(&videos).Error
	return videos, err
}
