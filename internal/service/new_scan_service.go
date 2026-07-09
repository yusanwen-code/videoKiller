// 文件: new_scan_service.go
// 职责: ScanService构造函数

package service

import (
	"video-deduper/internal/interfaces"
)

// NewScanService 创建扫描服务实例
func NewScanService(
	videoRepo interfaces.VideoRepository,
	fingerprintRepo interfaces.FingerprintRepository,
	duplicateGroupRepo interfaces.DuplicateGroupRepository,
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository,
	scanRecordRepo interfaces.ScanRecordRepository,
	scanner interfaces.Scanner,
) interfaces.ScanService {
	return &scanService{
		videoRepo:              videoRepo,
		fingerprintRepo:        fingerprintRepo,
		duplicateGroupRepo:     duplicateGroupRepo,
		duplicateGroupItemRepo: duplicateGroupItemRepo,
		scanRecordRepo:         scanRecordRepo,
		scanner:                scanner,
	}
}
