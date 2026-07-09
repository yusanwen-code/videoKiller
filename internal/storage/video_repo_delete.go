// 文件: video_repo_delete.go
// 职责: VideoRepository.Delete方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Delete 删除视频记录
func (r *videoRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&models.Video{}, id).Error
}
