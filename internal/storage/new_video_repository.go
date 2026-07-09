// 文件: new_video_repository.go
// 职责: VideoRepository构造函数

package storage

import (
	"gorm.io/gorm"
	"video-deduper/internal/interfaces"
)

// NewVideoRepository 创建视频仓储实例
func NewVideoRepository(gormDB *gorm.DB) interfaces.VideoRepository {
	return &videoRepository{db: gormDB}
}
