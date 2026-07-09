// 文件: fingerprint_repo_find_by_phash.go
// 职责: FingerprintRepository.FindByPHash方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindByPHash 按pHash查找指纹
func (r *fingerprintRepository) FindByPHash(ctx context.Context, phash string) ([]*models.VideoFingerprint, error) {
	var fps []*models.VideoFingerprint
	err := r.db.WithContext(ctx).
		Where("phash = ?", phash).
		Find(&fps).Error
	return fps, err
}
