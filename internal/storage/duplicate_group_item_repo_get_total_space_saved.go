// 文件: duplicate_group_item_repo_get_total_space_saved.go
// 职责: DuplicateGroupItemRepository.GetTotalSpaceSaved方法

package storage

import (
	"context"
)

// GetTotalSpaceSaved 计算推荐删除项可释放的总空间
func (r *duplicateGroupItemRepository) GetTotalSpaceSaved(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(v.file_size), 0)
		FROM duplicate_group_items dgi
		JOIN videos v ON dgi.video_id = v.id
		WHERE dgi.is_recommended = ?
	`, true).Scan(&total).Error
	return total, err
}
