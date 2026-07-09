//go:build wireinject

// 文件: wire.go
// 职责: Recommender模块Wire Provider集合

package recommender

import "github.com/google/wire"

// RecommenderProviderSet 推荐模块Provider集合
var RecommenderProviderSet = wire.NewSet(
	NewRecommender,
)
