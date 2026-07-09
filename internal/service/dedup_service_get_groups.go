// 文件: dedup_service_get_groups.go
// 职责: DedupService.GetGroups方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetGroups 获取所有重复分组
func (s *dedupService) GetGroups(ctx context.Context) ([]*models.DuplicateGroupDTO, error) {
	return s.duplicateGroupRepo.ListWithItems(ctx)
}
