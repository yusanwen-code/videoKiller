// 文件: new_scanner.go
// 职责: scanner构造函数

package scanner

import "video-deduper/internal/interfaces"

// NewScanner 创建扫描器实例
func NewScanner() interfaces.Scanner {
	return &scanner{}
}
