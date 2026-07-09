// 文件: dedup_service_get_group_detail.go
// 职责: DedupService.GetGroupDetail方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetGroupDetail 获取分组详情
func (s *dedupService) GetGroupDetail(ctx context.Context, groupID int64) (*models.DuplicateGroupDTO, error) {
	group, err := s.duplicateGroupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}

	items, err := s.duplicateGroupItemRepo.FindByGroupID(ctx, groupID)
	if err != nil {
		return nil, err
	}

	return &models.DuplicateGroupDTO{
		ID:         group.ID,
		VideoCount: group.VideoCount,
		TotalSize:  group.TotalSize,
		Similarity: group.Similarity,
		Status:     group.Status,
		Items:      toGroupItems(items),
	}, nil
}

func toGroupItems(items []*models.DuplicateGroupItem) []models.DuplicateGroupItem {
	result := make([]models.DuplicateGroupItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	return result
}
