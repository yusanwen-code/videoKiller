// 文件: format_duration.go
// 职责: 格式化时长

package utils

import "fmt"

// FormatDuration 将秒数格式化为 hh:mm:ss 字符串
func FormatDuration(seconds float64) string {
	h := int(seconds) / 3600
	m := (int(seconds) % 3600) / 60
	s := int(seconds) % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
