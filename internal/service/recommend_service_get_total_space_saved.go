// 文件: recommend_service_get_total_space_saved.go
// 职责: RecommendService.GetTotalSpaceSaved方法

package service

import (
	"context"
)

// GetTotalSpaceSaved 获取推荐删除可释放的总空间
func (s *recommendService) GetTotalSpaceSaved(ctx context.Context) (int64, error) {
	return s.duplicateGroupItemRepo.GetTotalSpaceSaved(ctx)
}
