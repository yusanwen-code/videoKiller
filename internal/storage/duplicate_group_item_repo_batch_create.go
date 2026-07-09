// 文件: duplicate_group_item_repo_batch_create.go
// 职责: DuplicateGroupItemRepository.BatchCreate方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// BatchCreate 批量创建重复分组项
func (r *duplicateGroupItemRepository) BatchCreate(ctx context.Context, items []*models.DuplicateGroupItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(items, 100).Error
}
