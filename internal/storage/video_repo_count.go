// 文件: video_repo_count.go
// 职责: VideoRepository.Count方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Count 统计活跃视频总数
func (r *videoRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Video{}).Where("status = ?", "active").Count(&count).Error
	return count, err
}
