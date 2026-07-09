// 文件: video_repo_get_by_path.go
// 职责: VideoRepository.GetByPath方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// GetByPath 按路径获取视频
func (r *videoRepository) GetByPath(ctx context.Context, path string) (*models.Video, error) {
	var video models.Video
	if err := r.db.WithContext(ctx).Where("file_path = ?", path).First(&video).Error; err != nil {
		return nil, err
	}
	return &video, nil
}
