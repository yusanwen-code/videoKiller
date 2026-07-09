// 文件: new_generator.go
// 职责: generator构造函数

package fingerprint

import "video-deduper/internal/interfaces"

// NewGenerator 创建指纹生成器实例
func NewGenerator() interfaces.FingerprintGenerator {
	return &generator{}
}
