// 文件: parse_resolution.go
// 职责: 解析分辨率

package utils

import "fmt"

// ParseResolution 将宽高转换为分辨率字符串
func ParseResolution(width, height int) string {
	if width <= 0 || height <= 0 {
		return "unknown"
	}
	return fmt.Sprintf("%dx%d", width, height)
}
