// 文件: duplicate_group_repo_get_by_id.go
// 职责: DuplicateGroupRepository.GetByID方法

package storage

import (
	"context"
	"video-deduper/internal/models"
)

// GetByID 按ID获取重复分组
func (r *duplicateGroupRepository) GetByID(ctx context.Context, id int64) (*models.DuplicateGroup, error) {
	var group models.DuplicateGroup
	if err := r.db.WithContext(ctx).First(&group, id).Error; err != nil {
		return nil, err
	}
	return &group, nil
}
