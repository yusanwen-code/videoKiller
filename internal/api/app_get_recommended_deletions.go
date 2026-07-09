// 文件: app_get_recommended_deletions.go
// 职责: App.GetRecommendedDeletions方法

package api

import (
	"video-deduper/internal/models"
)

// GetRecommendedDeletions 获取推荐删除列表
func (a *App) GetRecommendedDeletions() ([]*models.DeleteRecommendationDTO, error) {
	return a.recommendService.GetRecommendedDeletions(a.ctx)
}
