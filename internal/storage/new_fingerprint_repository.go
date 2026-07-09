// 文件: new_fingerprint_repository.go
// 职责: FingerprintRepository构造函数

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewFingerprintRepository 创建指纹仓储实例
func NewFingerprintRepository(gormDB *gorm.DB) interfaces.FingerprintRepository {
	return &fingerprintRepository{db: gormDB}
}
