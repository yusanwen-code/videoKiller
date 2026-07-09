// 文件: get_file_info.go
// 职责: 获取文件信息

package scanner

import (
	"os"
	"video-deduper/internal/interfaces"
	"video-deduper/internal/utils"
)

// getFileInfo 获取视频文件信息
func getFileInfo(path string) (*interfaces.VideoFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	hash, err := utils.CalculateVideoHash(path)
	if err != nil {
		hash = ""
	}

	return &interfaces.VideoFile{
		Path: path,
		Size: info.Size(),
		MD5:  hash,
	}, nil
}
