// 文件: dedup_service_find_duplicates.go
// 职责: DedupService.FindDuplicates方法

package service

import (
	"context"
	"fmt"
	"video-deduper/internal/models"
)

// FindDuplicates 查找所有重复视频分组
func (s *dedupService) FindDuplicates(ctx context.Context, progressChan chan<- string) error {
	videos, err := s.videoRepo.List(ctx, 0, 10000)
	if err != nil {
		return err
	}

	var allFingerprints []*models.VideoFingerprint
	for _, video := range videos {
		fps, err := s.fingerprintRepo.GetByVideoID(ctx, video.ID)
		if err != nil {
			continue
		}
		allFingerprints = append(allFingerprints, fps...)
	}

	groups, members, err := s.matcher.FindDuplicates(ctx, videos, allFingerprints)
	if err != nil {
		return err
	}

	_ = s.duplicateGroupRepo.DeleteAll(ctx)
	for i, group := range groups {
		if err := s.duplicateGroupRepo.Create(ctx, group); err != nil {
			continue
		}

		groupID := group.ID
		for _, videoID := range members[i] {
			item := &models.DuplicateGroupItem{
				GroupID: groupID,
				VideoID: videoID,
			}
			if createErr := s.duplicateGroupItemRepo.Create(ctx, item); createErr != nil {
				progressChan <- fmt.Sprintf("failed to create item for video %d: %v", videoID, createErr)
			}
		}
		progressChan <- fmt.Sprintf("group %d created with %d videos", groupID, len(members[i]))
	}

	return nil
}
