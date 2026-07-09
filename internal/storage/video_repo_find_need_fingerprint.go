// 文件: video_repo_find_need_fingerprint.go
// 职责: VideoRepository.FindNeedFingerprint方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindNeedFingerprint 查找需要生成指纹的活跃视频（暂无指纹记录）
func (r *videoRepository) FindNeedFingerprint(ctx context.Context, limit int) ([]*models.Video, error) {
	var videos []*models.Video
	err := r.db.WithContext(ctx).
		Where("status = ? AND id NOT IN (SELECT DISTINCT video_id FROM video_fingerprints)", "active").
		Order("created_at ASC").
		Limit(limit).
		Find(&videos).Error
	return videos, err
}
