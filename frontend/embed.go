// 文件: embed.go
// 职责: 嵌入前端构建产物

package frontend

import "embed"

// Assets 嵌入的前端静态资源
//
//go:embed dist
var Assets embed.FS
