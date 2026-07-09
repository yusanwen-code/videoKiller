// 文件: duplicate_group_item_repo_update_retain_score.go
// 职责: DuplicateGroupItemRepository.UpdateRetainScore方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// UpdateRetainScore 更新保留分数
func (r *duplicateGroupItemRepository) UpdateRetainScore(ctx context.Context, id int64, score float64) error {
	return r.db.WithContext(ctx).
		Model(&models.DuplicateGroupItem{}).
		Where("id = ?", id).
		Update("retain_score", score).Error
}
