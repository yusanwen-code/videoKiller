// 文件: duplicate_group_repo_create.go
// 职责: DuplicateGroupRepository.Create方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// Create 创建重复分组
func (r *duplicateGroupRepository) Create(ctx context.Context, group *models.DuplicateGroup) error {
	return r.db.WithContext(ctx).Create(group).Error
}
