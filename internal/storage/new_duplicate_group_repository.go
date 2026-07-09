// 文件: new_duplicate_group_repository.go
// 职责: DuplicateGroupRepository构造函数

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewDuplicateGroupRepository 创建重复分组仓储实例
func NewDuplicateGroupRepository(gormDB *gorm.DB) interfaces.DuplicateGroupRepository {
	return &duplicateGroupRepository{db: gormDB}
}
