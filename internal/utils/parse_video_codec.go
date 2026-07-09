// 文件: parse_video_codec.go
// 职责: 解析视频编码格式

package utils

// ParseVideoCodec 从codec字符串中提取标准化编码名称
func ParseVideoCodec(codec string) string {
	if codec == "" {
		return "unknown"
	}
	return codec
}
