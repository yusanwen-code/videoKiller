//go:build wireinject

// 文件: wire.go
// 职责: Service模块Wire Provider集合

package service

import "github.com/google/wire"

// ServiceProviderSet 服务模块Provider集合
var ServiceProviderSet = wire.NewSet(
	NewScanService,
	NewDedupService,
	NewRecommendService,
	NewSettingsService,
)
