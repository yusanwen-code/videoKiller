// 文件: video_repo_list.go
// 职责: VideoRepository.List方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// List 分页获取活跃视频列表
func (r *videoRepository) List(ctx context.Context, offset, limit int) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.WithContext(ctx).Where("status = ?", "active").Order("created_at DESC").Offset(offset).Limit(limit).Find(&videos).Error
	return videos, err
}
