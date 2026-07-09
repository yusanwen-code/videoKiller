// 文件: filter_video_files.go
// 职责: 过滤视频文件

package scanner

import (
	"path/filepath"
	"strings"
	"video-deduper/internal/utils"
)

// filterVideoFiles 根据扩展名判断是否为视频文件
func filterVideoFiles(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, videoExt := range utils.VideoExtensions {
		if ext == videoExt {
			return true
		}
	}
	return false
}
