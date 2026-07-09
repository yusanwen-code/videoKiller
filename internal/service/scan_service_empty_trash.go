// 文件: scan_service_empty_trash.go
// 职责: ScanService.EmptyTrash方法

package service

import (
	"context"
	"os"
)

// EmptyTrash 清空回收站
func (s *scanService) EmptyTrash(ctx context.Context) error {
	return os.RemoveAll(".video-deduper-trash")
}
