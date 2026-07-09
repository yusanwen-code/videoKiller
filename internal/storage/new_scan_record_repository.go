// 文件: new_scan_record_repository.go
// 职责: ScanRecordRepository构造函数

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewScanRecordRepository 创建扫描记录仓储实例
func NewScanRecordRepository(db *gorm.DB) interfaces.ScanRecordRepository {
	return &scanRecordRepository{db: db}
}
