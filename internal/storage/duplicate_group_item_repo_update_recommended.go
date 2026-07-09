// 文件: duplicate_group_item_repo_update_recommended.go
// 职责: DuplicateGroupItemRepository.UpdateRecommended方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// UpdateRecommended 更新推荐删除状态
func (r *duplicateGroupItemRepository) UpdateRecommended(ctx context.Context, id int64, recommended bool) error {
	return r.db.WithContext(ctx).
		Model(&models.DuplicateGroupItem{}).
		Where("id = ?", id).
		Update("is_recommended", recommended).Error
}
