// 文件: duplicate_group_repo_list_all.go
// 职责: DuplicateGroupRepository.ListAll方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// ListAll 获取所有重复分组
func (r *duplicateGroupRepository) ListAll(ctx context.Context) ([]*models.DuplicateGroup, error) {
	var groups []*models.DuplicateGroup
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&groups).Error
	return groups, err
}
