// 文件: scan_directory.go
// 职责: scanner.ScanDirectory方法

package scanner

import (
	"context"
	"video-deduper/internal/interfaces"
)

// ScanDirectory 扫描目录查找视频文件
func (s *scanner) ScanDirectory(ctx context.Context, path string, recursive bool) ([]interfaces.VideoFile, error) {
	paths, err := walkDirectory(ctx, path, recursive)
	if err != nil {
		return nil, err
	}

	var files []interfaces.VideoFile
	for _, p := range paths {
		info, err := getFileInfo(p)
		if err != nil {
			continue
		}
		files = append(files, *info)
	}
	return files, nil
}
