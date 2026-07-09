// 文件: recommend_service.go
// 职责: 定义recommendService结构体

package service

import (
	"video-deduper/internal/interfaces"
)

// recommendService 推荐服务实现
type recommendService struct {
	duplicateGroupRepo     interfaces.DuplicateGroupRepository
	duplicateGroupItemRepo interfaces.DuplicateGroupItemRepository
	videoRepo              interfaces.VideoRepository
	recommender            interfaces.Recommender
}

// 确保实现接口
var _ interfaces.RecommendService = (*recommendService)(nil)
