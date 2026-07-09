// 文件: video_repo_get_by_id.go
// 职责: VideoRepository.GetByID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// GetByID 按ID获取视频
func (r *videoRepository) GetByID(ctx context.Context, id int64) (*models.Video, error) {
	var video models.Video
	if err := r.db.WithContext(ctx).First(&video, id).Error; err != nil {
		return nil, err
	}
	return &video, nil
}
