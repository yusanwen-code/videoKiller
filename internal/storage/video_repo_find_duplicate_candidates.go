// 文件: video_repo_find_duplicate_candidates.go
// 职责: VideoRepository.FindDuplicateCandidates方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindDuplicateCandidates 查找潜在重复候选视频（L1+L2筛选）
func (r *videoRepository) FindDuplicateCandidates(ctx context.Context, video *models.Video) ([]*models.Video, error) {
	sizeMin := int64(float64(video.FileSize) * 0.8)
	sizeMax := int64(float64(video.FileSize) * 1.2)
	durationMin := video.Duration * 0.9
	durationMax := video.Duration * 1.1

	var videos []*models.Video
	err := r.db.WithContext(ctx).
		Where("id != ? AND status = ? AND file_size BETWEEN ? AND ? AND duration BETWEEN ? AND ?",
			video.ID, "active", sizeMin, sizeMax, durationMin, durationMax).
		Find(&videos).Error
	return videos, err
}
