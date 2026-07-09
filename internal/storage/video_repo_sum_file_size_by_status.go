// 文件: video_repo_sum_file_size_by_status.go
// 职责: VideoRepository.SumFileSizeByStatus方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// SumFileSizeByStatus 按状态统计视频文件总大小
func (r *videoRepository) SumFileSizeByStatus(ctx context.Context, status string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&models.Video{}).Where("status = ?", status).Select("COALESCE(SUM(file_size), 0)").Scan(&total).Error
	return total, err
}
