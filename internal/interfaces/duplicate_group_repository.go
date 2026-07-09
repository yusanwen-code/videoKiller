// 文件: duplicate_group_repository.go
// 职责: 定义DuplicateGroupRepository接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// DuplicateGroupRepository 重复分组数据访问接口
type DuplicateGroupRepository interface {
	Create(ctx context.Context, group *models.DuplicateGroup) error
	GetByID(ctx context.Context, id int64) (*models.DuplicateGroup, error)
	ListAll(ctx context.Context) ([]*models.DuplicateGroup, error)
	ListWithItems(ctx context.Context) ([]*models.DuplicateGroupDTO, error)
	Delete(ctx context.Context, id int64) error
	DeleteAll(ctx context.Context) error
}
