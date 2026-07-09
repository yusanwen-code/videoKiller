//go:build wireinject

// 文件: wire.go
// 职责: API模块Wire Provider集合

package api

import "github.com/google/wire"

// APIProviderSet API模块Provider集合
var APIProviderSet = wire.NewSet(
	NewApp,
)
