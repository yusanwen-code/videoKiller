// 文件: constants.go
// 职责: 全局常量定义

package utils

// 应用常量
const (
	AppName        = "VideoDeduper"
	AppDescription = "智能视频去重工具"
	DefaultDBPath  = "video-deduper.db"
	TrashDirName   = ".video-deduper-trash"
)

// 默认设置常量
const (
	DefaultPhashThreshold    = 0.9
	DefaultDurationTolerance = 0.1
	DefaultFileSizeTolerance = 0.2
	DefaultMaxFramesPerVideo = 10
	DefaultScanConcurrency   = 4
)

// 视频扩展名
var VideoExtensions = []string{".mp4", ".avi", ".mkv", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".mpg", ".mpeg", ".3gp"}
