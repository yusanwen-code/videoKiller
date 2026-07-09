// 文件: dedup_service_generate_fingerprints.go
// 职责: DedupService.GenerateFingerprints方法

package service

import (
	"context"
)

// GenerateFingerprints 为所有未生成指纹的视频生成指纹
func (s *dedupService) GenerateFingerprints(ctx context.Context, progressChan chan<- string) error {
	const batchSize = 10
	for {
		videos, err := s.videoRepo.FindNeedFingerprint(ctx, batchSize)
		if err != nil {
			return err
		}
		if len(videos) == 0 {
			break
		}

		for _, video := range videos {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			progressChan <- video.FilePath
			fps, err := s.generator.Generate(ctx, video, 10)
			if err != nil {
				continue
			}
			if len(fps) > 0 {
				_ = s.fingerprintRepo.BatchCreate(ctx, fps)
			}
		}
	}
	return nil
}
