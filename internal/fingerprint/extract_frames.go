// 文件: extract_frames.go
// 职责: 提取视频关键帧

package fingerprint

import (
	"context"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"video-deduper/internal/models"
)

// extractFrames 从视频中提取关键帧图像
func extractFrames(ctx context.Context, video *models.Video, maxFrames int) ([]image.Image, []float64, error) {
	if video.Duration <= 0 {
		return nil, nil, fmt.Errorf("invalid video duration")
	}

	step := video.Duration / float64(maxFrames+1)
	var frames []image.Image
	var timestamps []float64

	tmpDir, err := os.MkdirTemp("", "video-deduper-*")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	for i := 1; i <= maxFrames; i++ {
		ts := step * float64(i)
		outPath := filepath.Join(tmpDir, fmt.Sprintf("frame_%d.jpg", i))
		cmd := exec.CommandContext(ctx, "ffmpeg",
			"-ss", strconv.FormatFloat(ts, 'f', 3, 64),
			"-i", video.FilePath,
			"-vframes", "1",
			"-q:v", "2",
			outPath,
		)
		if err := cmd.Run(); err != nil {
			continue
		}

		img, err := loadImage(outPath)
		if err != nil {
			continue
		}
		frames = append(frames, img)
		timestamps = append(timestamps, ts)
	}

	if len(frames) == 0 {
		return nil, nil, fmt.Errorf("no frames extracted")
	}
	return frames, timestamps, nil
}
