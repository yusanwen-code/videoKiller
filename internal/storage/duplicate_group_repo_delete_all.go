// 文件: duplicate_group_repo_delete_all.go
// 职责: DuplicateGroupRepository.DeleteAll方法

package storage

import (
	"context"
	"video-deduper/internal/models"
	"gorm.io/gorm"
)

// DeleteAll 清空所有重复分组及其项
func (r *duplicateGroupRepository) DeleteAll(ctx context.Context) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1 = 1").Delete(&models.DuplicateGroupItem{}).Error; err != nil {
			return err
		}
		return tx.Where("1 = 1").Delete(&models.DuplicateGroup{}).Error
	})
}
