// 文件: scanner.go
// 职责: 定义Scanner接口

package interfaces

import (
	"context"
)

// VideoFile 视频文件信息
type VideoFile struct {
	Path string
	Size int64
	MD5  string
}

// VideoMetadata 视频元数据
type VideoMetadata struct {
	Duration float64
	Width    int
	Height   int
	Bitrate  int64
	Codec    string
	FPS      float64
}

// Scanner 扫描接口
type Scanner interface {
	ScanDirectory(ctx context.Context, path string, recursive bool) ([]VideoFile, error)
	ExtractMetadata(filePath string) (*VideoMetadata, error)
}
