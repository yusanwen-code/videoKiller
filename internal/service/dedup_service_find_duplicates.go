// 文件: dedup_service_find_duplicates.go
// 职责: DedupService.FindDuplicates方法

package service

import (
	"context"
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

	groups, err := s.matcher.FindDuplicates(ctx, videos, allFingerprints)
	if err != nil {
		return err
	}

	_ = s.duplicateGroupRepo.DeleteAll(ctx)
	for _, group := range groups {
		if err := s.duplicateGroupRepo.Create(ctx, group); err != nil {
			continue
		}
	}

	return nil
}
