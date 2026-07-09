// 文件: close_db_default.go
// 职责: 关闭默认数据库连接

package storage

// CloseDB 关闭默认数据库连接
func CloseDB() error {
	return closeDBInternal(GetDB())
}
