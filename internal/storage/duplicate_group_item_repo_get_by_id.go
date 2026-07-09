// 文件: duplicate_group_item_repo_get_by_id.go
// 职责: DuplicateGroupItemRepository.GetByID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// GetByID 按ID获取重复分组项
func (r *duplicateGroupItemRepository) GetByID(ctx context.Context, id int64) (*models.DuplicateGroupItem, error) {
	var item models.DuplicateGroupItem
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
