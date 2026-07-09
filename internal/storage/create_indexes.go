// 文件: create_indexes.go
// 职责: 创建数据库索引

package storage

import (
	"fmt"
	"gorm.io/gorm"
)

// createIndexes 创建额外的数据库索引
func createIndexes(gormDB *gorm.DB) error {
	indexes := []struct {
		table  string
		column string
	}{
		{"videos", "file_name"},
		{"video_fingerprints", "phash"},
		{"duplicate_group_items", "group_id"},
		{"duplicate_group_items", "video_id"},
		{"duplicate_group_items", "is_recommended"},
		{"scan_records", "created_at"},
	}

	for _, idx := range indexes {
		indexName := fmt.Sprintf("idx_%s_%s", idx.table, idx.column)
		if err := gormDB.Exec(fmt.Sprintf(
			"CREATE INDEX IF NOT EXISTS %s ON %s(%s)",
			indexName, idx.table, idx.column,
		)).Error; err != nil {
			return fmt.Errorf("failed to create index %s: %w", indexName, err)
		}
	}

	return nil
}
