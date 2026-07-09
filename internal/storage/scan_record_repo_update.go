// 文件: scan_record_repo_update.go
// 职责: ScanRecordRepository.Update方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Update 更新扫描记录
func (r *scanRecordRepository) Update(ctx context.Context, record *models.ScanRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}
