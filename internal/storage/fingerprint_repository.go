// 文件: fingerprint_repository.go
// 职责: 定义fingerprintRepository结构体

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// fingerprintRepository 指纹仓储实现
type fingerprintRepository struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.FingerprintRepository = (*fingerprintRepository)(nil)
