//go:build wireinject

// 文件: wire.go
// 职责: Fingerprint模块Wire Provider集合

package fingerprint

import "github.com/google/wire"

// FingerprintProviderSet 指纹模块Provider集合
var FingerprintProviderSet = wire.NewSet(
	NewGenerator,
)
