// 文件: scan_service.go
// 职责: 定义scanService结构体

package service

import (
	"video-deduper/internal/interfaces"
)

// scanService 扫描服务实现
type scanService struct {
	videoRepo              interfaces.VideoRepository
	fingerprintRepo        interfaces.FingerprintRepository
	duplicateGroupRepo     interfaces.DuplicateGroupRepository
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository
	scanRecordRepo         interfaces.ScanRecordRepository
	scanner                interfaces.Scanner
	cancelFn               func()
}

// 确保实现接口
var _ interfaces.ScanService = (*scanService)(nil)
