// 文件: fingerprint_repo_create.go
// 职责: FingerprintRepository.Create方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Create 创建指纹记录
func (r *fingerprintRepository) Create(ctx context.Context, fp *models.VideoFingerprint) error {
	return r.db.WithContext(ctx).Create(fp).Error
}
