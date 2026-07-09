// 文件: video_repository.go
// 职责: 定义videoRepository结构体

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// videoRepository 视频仓储实现
type videoRepository struct {
	db *gorm.DB
}

// 确保实现接口
var _ interfaces.VideoRepository = (*videoRepository)(nil)
