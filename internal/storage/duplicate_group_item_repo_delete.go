// 文件: duplicate_group_item_repo_delete.go
// 职责: DuplicateGroupItemRepository.Delete方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Delete 删除重复分组项
func (r *duplicateGroupItemRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&models.DuplicateGroupItem{}, id).Error
}
