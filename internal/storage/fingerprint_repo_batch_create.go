// 文件: fingerprint_repo_batch_create.go
// 职责: FingerprintRepository.BatchCreate方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// BatchCreate 批量创建指纹记录
func (r *fingerprintRepository) BatchCreate(ctx context.Context, fps []*models.VideoFingerprint) error {
	if len(fps) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(fps, 100).Error
}
