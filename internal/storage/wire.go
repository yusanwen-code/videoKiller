//go:build wireinject

// 文件: wire.go
// 职责: Storage模块Wire Provider集合

package storage

import "github.com/google/wire"

// StorageProviderSet 存储模块Provider集合
var StorageProviderSet = wire.NewSet(
	InitDB,
	NewVideoRepository,
	NewFingerprintRepository,
	NewDuplicateGroupRepository,
	NewDuplicateGroupItemRepository,
	NewScanRecordRepository,
)
