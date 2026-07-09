// 文件: duplicate_group_item_repo_find_recommended.go
// 职责: DuplicateGroupItemRepository.FindRecommended方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// FindRecommended 查找所有被推荐删除的项
func (r *duplicateGroupItemRepository) FindRecommended(ctx context.Context) ([]*models.DuplicateGroupItem, error) {
	var items []*models.DuplicateGroupItem
	err := r.db.WithContext(ctx).
		Where("is_recommended = ?", true).
		Order("retain_score ASC").
		Find(&items).Error
	return items, err
}
