// 文件: fingerprint_repo_get_by_video_id.go
// 职责: FingerprintRepository.GetByVideoID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// GetByVideoID 按视频ID获取指纹
func (r *fingerprintRepository) GetByVideoID(ctx context.Context, videoID int64) ([]*models.VideoFingerprint, error) {
	var fps []*models.VideoFingerprint
	err := r.db.WithContext(ctx).
		Where("video_id = ?", videoID).
		Order("frame_index ASC").
		Find(&fps).Error
	return fps, err
}
