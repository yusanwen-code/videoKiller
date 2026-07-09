// 文件: scan_record_repo_list_all.go
// 职责: ScanRecordRepository.ListAll方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// ListAll 获取所有扫描记录
func (r *scanRecordRepository) ListAll(ctx context.Context) ([]models.ScanRecord, error) {
	var records []models.ScanRecord
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&records).Error
	return records, err
}
