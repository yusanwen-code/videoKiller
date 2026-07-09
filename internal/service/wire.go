//go:build wireinject

// 文件: wire.go
// 职责: Service模块Wire Provider集合

package service

import (
	"github.com/google/wire"
	"video-deduper/internal/interfaces"
)

// ServiceProviderSet 服务模块Provider集合
var ServiceProviderSet = wire.NewSet(
	NewScanService,
	NewDedupService,
	NewRecommendService,
	NewSettingsService,

	wire.Bind(new(interfaces.ScanService), new(*scanService)),
	wire.Bind(new(interfaces.DedupService), new(*dedupService)),
	wire.Bind(new(interfaces.RecommendService), new(*recommendService)),
	wire.Bind(new(interfaces.SettingsService), new(*settingsService)),
)
