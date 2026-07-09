// 文件: video_repository.go
// 职责: 定义VideoRepository接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// VideoRepository 视频数据访问接口
type VideoRepository interface {
	Create(ctx context.Context, video *models.Video) error
	GetByID(ctx context.Context, id int64) (*models.Video, error)
	GetByPath(ctx context.Context, path string) (*models.Video, error)
	Update(ctx context.Context, video *models.Video) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, offset, limit int) ([]*models.Video, error)
	FindDeleted(ctx context.Context) ([]*models.Video, error)
	FindByDurationRange(ctx context.Context, min, max float64) ([]*models.Video, error)
	FindDuplicateCandidates(ctx context.Context, video *models.Video) ([]*models.Video, error)
	FindNeedFingerprint(ctx context.Context, limit int) ([]*models.Video, error)
	Count(ctx context.Context) (int64, error)
	SumFileSizeByStatus(ctx context.Context, status string) (int64, error)
}
