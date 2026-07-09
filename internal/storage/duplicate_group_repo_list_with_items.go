// 文件: duplicate_group_repo_list_with_items.go
// 职责: DuplicateGroupRepository.ListWithItems方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// ListWithItems 获取所有重复分组及其包含的项
func (r *duplicateGroupRepository) ListWithItems(ctx context.Context) ([]*models.DuplicateGroupDTO, error) {
	var groups []*models.DuplicateGroup
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&groups).Error; err != nil {
		return nil, err
	}

	var result []*models.DuplicateGroupDTO
	for _, g := range groups {
		var items []models.DuplicateGroupItem
		if err := r.db.WithContext(ctx).
			Where("group_id = ?", g.ID).
			Find(&items).Error; err != nil {
			return nil, err
		}

		result = append(result, &models.DuplicateGroupDTO{
			ID:         g.ID,
			VideoCount: g.VideoCount,
			TotalSize:  g.TotalSize,
			Similarity: g.Similarity,
			Status:     g.Status,
			Items:      items,
		})
	}

	return result, nil
}
