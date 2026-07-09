// 文件: duplicate_group_item_repository.go
// 职责: 定义DuplicateGroupItemRepository接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// DuplicateGroupItemRepository 重复分组项数据访问接口
type DuplicateGroupItemRepository interface {
	Create(ctx context.Context, item *models.DuplicateGroupItem) error
	BatchCreate(ctx context.Context, items []*models.DuplicateGroupItem) error
	GetByID(ctx context.Context, id int64) (*models.DuplicateGroupItem, error)
	FindByGroupID(ctx context.Context, groupID int64) ([]*models.DuplicateGroupItem, error)
	FindRecommended(ctx context.Context) ([]*models.DuplicateGroupItem, error)
	UpdateRetainScore(ctx context.Context, id int64, score float64) error
	UpdateRecommended(ctx context.Context, id int64, recommended bool) error
	Delete(ctx context.Context, id int64) error
	GetTotalSpaceSaved(ctx context.Context) (int64, error)
}
