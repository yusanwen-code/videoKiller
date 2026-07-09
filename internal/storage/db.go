// 文件: db.go
// 职责: 数据库连接持有者（通过InitDB初始化，Wire注入）

package storage

import "gorm.io/gorm"

// db 数据库连接实例（由InitDB初始化后注入各Repository）
var db *gorm.DB

// GetDB 返回当前数据库连接
func GetDB() *gorm.DB {
	return db
}
