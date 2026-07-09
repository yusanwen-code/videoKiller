// 文件: close_db.go
// 职责: 关闭数据库连接

package storage

import (
	"fmt"
	"gorm.io/gorm"
)

// closeDBInternal 关闭数据库连接
func closeDBInternal(gormDB *gorm.DB) error {
	if gormDB == nil {
		return nil
	}
	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql db: %w", err)
	}
	return sqlDB.Close()
}
