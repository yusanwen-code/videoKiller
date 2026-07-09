//go:build wireinject

// 文件: wire.go
// 职责: Storage模块Wire Provider集合

package storage

import (
	"github.com/google/wire"
	"video-deduper/internal/interfaces"
)

// StorageProviderSet 存储模块Provider集合
var StorageProviderSet = wire.NewSet(
	InitDB,
	NewVideoRepository,
	NewFingerprintRepository,
	NewDuplicateGroupRepository,
	NewDuplicateGroupItemRepository,

	wire.Bind(new(interfaces.VideoRepository), new(*videoRepository)),
	wire.Bind(new(interfaces.FingerprintRepository), new(*fingerprintRepository)),
	wire.Bind(new(interfaces.DuplicateGroupRepository), new(*duplicateGroupRepository)),
	wire.Bind(new(interfaces.DuplicateGroupItemRepository), new(*duplicateGroupItemRepository)),
)
