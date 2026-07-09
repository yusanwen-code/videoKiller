// 文件: init_db_default.go
// 职责: 使用默认路径初始化数据库

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/utils"
)

// InitDB 使用默认路径初始化数据库
func InitDB() (*gorm.DB, error) {
	return InitDBWithPath(utils.DefaultDBPath)
}
