// 文件: new_dedup_service.go
// 职责: DedupService构造函数

package service

import (
	"video-deduper/internal/interfaces"
)

// NewDedupService 创建去重服务实例
func NewDedupService(
	videoRepo interfaces.VideoRepository,
	fingerprintRepo interfaces.FingerprintRepository,
	duplicateGroupRepo interfaces.DuplicateGroupRepository,
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository,
	generator interfaces.FingerprintGenerator,
	matcher interfaces.Matcher,
) interfaces.DedupService {
	return &dedupService{
		videoRepo:              videoRepo,
		fingerprintRepo:        fingerprintRepo,
		duplicateGroupRepo:     duplicateGroupRepo,
		duplicateGroupItemRepo: duplicateGroupItemRepo,
		generator:              generator,
		matcher:                matcher,
	}
}
