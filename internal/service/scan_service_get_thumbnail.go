// 文件: scan_service_get_thumbnail.go
// 职责: ScanService.GetThumbnail方法

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// GetThumbnail 生成视频指定时间点的缩略图并返回临时文件路径
func (s *scanService) GetThumbnail(ctx context.Context, videoID int64, timestamp float64) (string, error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return "", fmt.Errorf("failed to get video: %w", err)
	}

	tmpDir := os.TempDir()
	outPath := filepath.Join(tmpDir, fmt.Sprintf("video-deduper-thumb-%d.jpg", videoID))

	cmd := exec.CommandContext(ctx,
		"ffmpeg",
		"-ss", fmt.Sprintf("%.3f", timestamp),
		"-i", video.FilePath,
		"-vframes", "1",
		"-q:v", "2",
		"-y",
		outPath,
	)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffmpeg failed: %w", err)
	}

	return outPath, nil
}
