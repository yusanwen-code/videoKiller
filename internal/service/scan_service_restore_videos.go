// 文件: scan_service_restore_videos.go
// 职责: ScanService.RestoreVideos方法

package service

import (
	"context"
	"fmt"
)

// RestoreVideos 恢复已删除视频（占位实现）
func (s *scanService) RestoreVideos(ctx context.Context, videoIDs []int64) error {
	return fmt.Errorf("not implemented")
}
