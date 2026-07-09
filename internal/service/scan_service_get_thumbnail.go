// 文件: scan_service_get_thumbnail.go
// 职责: ScanService.GetThumbnail方法

package service

import (
	"context"
	"fmt"
)

// GetThumbnail 获取视频缩略图路径（占位实现）
func (s *scanService) GetThumbnail(ctx context.Context, videoID int64, timestamp float64) (string, error) {
	return "", fmt.Errorf("not implemented")
}
