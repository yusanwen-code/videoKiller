// 文件: duplicate_group_item_repo_find_by_group_id.go
// 职责: DuplicateGroupItemRepository.FindByGroupID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindByGroupID 按分组ID查找所有项
func (r *duplicateGroupItemRepository) FindByGroupID(ctx context.Context, groupID int64) ([]*models.DuplicateGroupItem, error) {
	var items []*models.DuplicateGroupItem
	err := r.db.WithContext(ctx).
		Where("group_id = ?", groupID).
		Order("retain_score DESC").
		Find(&items).Error
	return items, err
}
