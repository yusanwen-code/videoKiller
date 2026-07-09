// 文件: recommend_service_generate.go
// 职责: RecommendService.GenerateRecommendations方法

package service

import (
	"context"
	"video-deduper/internal/models"
)

// GenerateRecommendations 生成删除推荐
func (s *recommendService) GenerateRecommendations(ctx context.Context) error {
	groups, err := s.duplicateGroupRepo.ListAll(ctx)
	if err != nil {
		return err
	}

	for _, group := range groups {
		items, err := s.duplicateGroupItemRepo.FindByGroupID(ctx, group.ID)
		if err != nil {
			continue
		}

		var videos []*models.Video
		for _, item := range items {
			video, err := s.videoRepo.GetByID(ctx, item.VideoID)
			if err != nil {
				continue
			}
			videos = append(videos, video)
		}

		recommended, err := s.recommender.Recommend(ctx, group, items, videos)
		if err != nil {
			continue
		}

		for _, item := range items {
			isRecommended := false
			for _, rec := range recommended {
				if rec.ID == item.ID {
					isRecommended = true
					break
				}
			}
			_ = s.duplicateGroupItemRepo.UpdateRecommended(ctx, item.ID, isRecommended)
		}
	}

	return nil
}
