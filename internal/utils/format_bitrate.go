// 文件: format_bitrate.go
// 职责: 格式化比特率

package utils

import "fmt"

// FormatBitrate 将比特率格式化为人类可读字符串
func FormatBitrate(bitrate int64) string {
	if bitrate >= 1000000 {
		return fmt.Sprintf("%.2f Mbps", float64(bitrate)/1000000)
	}
	if bitrate >= 1000 {
		return fmt.Sprintf("%.2f Kbps", float64(bitrate)/1000)
	}
	return fmt.Sprintf("%d bps", bitrate)
}
