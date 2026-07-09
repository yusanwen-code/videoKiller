// 文件: recommend_service.go
// 职责: 定义RecommendService接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// RecommendService 推荐服务接口
type RecommendService interface {
	GenerateRecommendations(ctx context.Context) error
	GetRecommendedDeletions(ctx context.Context) ([]*models.DeleteRecommendationDTO, error)
	GetTotalSpaceSaved(ctx context.Context) (int64, error)
}
