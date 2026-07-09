// 文件: scan_record_repository.go
// 职责: 定义ScanRecordRepository接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// ScanRecordRepository 扫描记录数据访问接口
type ScanRecordRepository interface {
	Create(ctx context.Context, record *models.ScanRecord) error
	Update(ctx context.Context, record *models.ScanRecord) error
	ListAll(ctx context.Context) ([]models.ScanRecord, error)
}
