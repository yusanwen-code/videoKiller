// 文件: matcher.go
// 职责: 定义matcher结构体

package matcher

import "video-deduper/internal/interfaces"

// matcher 重复检测实现
type matcher struct{}

// 确保实现接口
var _ interfaces.Matcher = (*matcher)(nil)
