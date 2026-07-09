// 文件: dedup_service.go
// 职责: 定义dedupService结构体

package service

import (
	"video-deduper/internal/interfaces"
)

// dedupService 去重服务实现
type dedupService struct {
	videoRepo             interfaces.VideoRepository
	fingerprintRepo       interfaces.FingerprintRepository
	duplicateGroupRepo    interfaces.DuplicateGroupRepository
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository
	generator             interfaces.FingerprintGenerator
	matcher               interfaces.Matcher
}

// 确保实现接口
var _ interfaces.DedupService = (*dedupService)(nil)
