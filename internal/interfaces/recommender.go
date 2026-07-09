// 文件: recommender.go
// 职责: 定义Recommender接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// Recommender 推荐接口
type Recommender interface {
	Recommend(ctx context.Context, group *models.DuplicateGroup, items []*models.DuplicateGroupItem, videos []*models.Video) ([]*models.DuplicateGroupItem, error)
}
