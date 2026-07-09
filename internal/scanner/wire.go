//go:build wireinject

// 文件: wire.go
// 职责: Scanner模块Wire Provider集合

package scanner

import (
	"github.com/google/wire"
	"video-deduper/internal/interfaces"
)

// ScannerProviderSet 扫描模块Provider集合
var ScannerProviderSet = wire.NewSet(
	NewScanner,
	wire.Bind(new(interfaces.Scanner), new(*scanner)),
)
