//go:build wireinject

// 文件: wire.go
// 职责: Matcher模块Wire Provider集合

package matcher

import "github.com/google/wire"

// MatcherProviderSet 匹配模块Provider集合
var MatcherProviderSet = wire.NewSet(
	NewMatcher,
)
