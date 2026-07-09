// 文件: duplicate_group_item_repo_create.go
// 职责: DuplicateGroupItemRepository.Create方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Create 创建重复分组项
func (r *duplicateGroupItemRepository) Create(ctx context.Context, item *models.DuplicateGroupItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}
