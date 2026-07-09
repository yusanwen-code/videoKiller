// 文件: scanner.go
// 职责: 定义scanner结构体

package scanner

import "video-deduper/internal/interfaces"

// scanner 扫描实现
type scanner struct{}

// 确保实现接口
var _ interfaces.Scanner = (*scanner)(nil)
