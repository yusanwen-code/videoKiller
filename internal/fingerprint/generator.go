// 文件: generator.go
// 职责: 定义generator结构体

package fingerprint

import "video-deduper/internal/interfaces"

// generator 指纹生成实现
type generator struct{}

// 确保实现接口
var _ interfaces.FingerprintGenerator = (*generator)(nil)
