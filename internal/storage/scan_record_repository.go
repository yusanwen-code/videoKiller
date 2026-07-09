// 文件: scan_record_repository.go
// 职责: ScanRecordRepository实现结构体

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// scanRecordRepository 扫描记录仓储实现
type scanRecordRepository struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.ScanRecordRepository = (*scanRecordRepository)(nil)
