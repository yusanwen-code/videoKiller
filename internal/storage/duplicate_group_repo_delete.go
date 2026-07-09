// 文件: duplicate_group_repo_delete.go
// 职责: DuplicateGroupRepository.Delete方法

package storage

import (
	"context"
	"video-deduper/internal/models"
	"gorm.io/gorm"
)

// Delete 删除重复分组（级联删除分组项）
func (r *duplicateGroupRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&models.DuplicateGroupItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.DuplicateGroup{}, id).Error
	})
}
