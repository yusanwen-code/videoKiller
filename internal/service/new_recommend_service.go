// 文件: new_recommend_service.go
// 职责: RecommendService构造函数

package service

import (
	"video-deduper/internal/interfaces"
)

// NewRecommendService 创建推荐服务实例
func NewRecommendService(
	duplicateGroupRepo interfaces.DuplicateGroupRepository,
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository,
	videoRepo interfaces.VideoRepository,
	recommender interfaces.Recommender,
) interfaces.RecommendService {
	return &recommendService{
		duplicateGroupRepo:     duplicateGroupRepo,
		duplicateGroupItemRepo: duplicateGroupItemRepo,
		videoRepo:              videoRepo,
		recommender:            recommender,
	}
}
