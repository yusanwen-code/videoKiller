// 文件: new_duplicate_group_item_repository.go
// 职责: DuplicateGroupItemRepository构造函数

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewDuplicateGroupItemRepository 创建重复分组项仓储实例
func NewDuplicateGroupItemRepository(gormDB *gorm.DB) interfaces.DuplicateGroupItemRepository {
	return &duplicateGroupItemRepository{db: gormDB}
}
