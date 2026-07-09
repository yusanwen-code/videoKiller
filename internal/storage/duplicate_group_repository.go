// 文件: duplicate_group_repository.go
// 职责: 定义duplicateGroupRepository结构体

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// duplicateGroupRepository 重复分组仓储实现
type duplicateGroupRepository struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.DuplicateGroupRepository = (*duplicateGroupRepository)(nil)
