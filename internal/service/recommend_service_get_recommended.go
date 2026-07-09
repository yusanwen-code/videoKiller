// 文件: recommend_service_get_recommended.go
// 职责: RecommendService.GetRecommendedDeletions方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GetRecommendedDeletions 获取所有推荐删除项
func (s *recommendService) GetRecommendedDeletions(ctx context.Context) ([]*models.DeleteRecommendationDTO, error) {
	items, err := s.duplicateGroupItemRepo.FindRecommended(ctx)
	if err != nil {
		return nil, err
	}

	var result []*models.DeleteRecommendationDTO
	for _, item := range items {
		video, err := s.videoRepo.GetByID(ctx, item.VideoID)
		if err != nil {
			continue
		}
		result = append(result, &models.DeleteRecommendationDTO{
			VideoID:     video.ID,
			FilePath:    video.FilePath,
			FileName:    video.FileName,
			FileSize:    video.FileSize,
			RetainScore: item.RetainScore,
			Reason:      item.Reason,
			GroupID:     item.GroupID,
		})
	}

	return result, nil
}
