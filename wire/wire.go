//go:build wireinject

// 文件: wire.go
// 职责: Wire构建入口

package wire

import (
	"github.com/google/wire"
	"video-deduper/internal/api"
	"video-deduper/internal/fingerprint"
	"video-deduper/internal/matcher"
	"video-deduper/internal/recommender"
	"video-deduper/internal/scanner"
	"video-deduper/internal/service"
	"video-deduper/internal/storage"
)

// InitializeApp 构建完整的App实例（Wire入口）
func InitializeApp() (*api.App, error) {
	wire.Build(
		storage.InitDB,

		scanner.ScannerProviderSet,
		fingerprint.FingerprintProviderSet,
		matcher.MatcherProviderSet,
		recommender.RecommenderProviderSet,
		storage.StorageProviderSet,
		service.ServiceProviderSet,
		api.APIProviderSet,
	)
	return nil, nil
}
