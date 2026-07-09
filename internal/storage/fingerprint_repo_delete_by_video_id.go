// 文件: fingerprint_repo_delete_by_video_id.go
// 职责: FingerprintRepository.DeleteByVideoID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// DeleteByVideoID 按视频ID删除指纹
func (r *fingerprintRepository) DeleteByVideoID(ctx context.Context, videoID int64) error {
	return r.db.WithContext(ctx).
		Where("video_id = ?", videoID).
		Delete(&models.VideoFingerprint{}).Error
}
