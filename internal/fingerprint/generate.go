// 文件: generate.go
// 职责: generator.Generate方法

package fingerprint

import (
	"context"
	"video-deduper/internal/models"
)

// Generate 生成视频指纹
func (g *generator) Generate(ctx context.Context, video *models.Video, maxFrames int) ([]*models.VideoFingerprint, error) {
	if maxFrames <= 0 {
		maxFrames = 10
	}

	frames, timestamps, err := extractFrames(ctx, video, maxFrames)
	if err != nil {
		return nil, err
	}

	var fingerprints []*models.VideoFingerprint
	for i, img := range frames {
		phash, err := calculatePHash(img)
		if err != nil {
			continue
		}
		fingerprints = append(fingerprints, &models.VideoFingerprint{
			VideoID:    video.ID,
			FrameIndex: i,
			Timestamp:  timestamps[i],
			PHash:      phash,
		})
	}

	return fingerprints, nil
}
