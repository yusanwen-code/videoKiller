// 文件: new_matcher.go
// 职责: matcher构造函数

package matcher

import "video-deduper/internal/interfaces"

// NewMatcher 创建匹配器实例
func NewMatcher() interfaces.Matcher {
	return &matcher{}
}
