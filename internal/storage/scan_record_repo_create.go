// 文件: scan_record_repo_create.go
// 职责: ScanRecordRepository.Create方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Create 创建扫描记录
func (r *scanRecordRepository) Create(ctx context.Context, record *models.ScanRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}
