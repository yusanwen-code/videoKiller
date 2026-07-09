// 文件: duplicate_group_item_repository.go
// 职责: 定义duplicateGroupItemRepository结构体

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// duplicateGroupItemRepository 重复分组项仓储实现
type duplicateGroupItemRepository struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.DuplicateGroupItemRepository = (*duplicateGroupItemRepository)(nil)
