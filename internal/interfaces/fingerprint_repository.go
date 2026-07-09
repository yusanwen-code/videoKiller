// 文件: fingerprint_repository.go
// 职责: 定义FingerprintRepository接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// FingerprintRepository 指纹数据访问接口
type FingerprintRepository interface {
	Create(ctx context.Context, fp *models.VideoFingerprint) error
	BatchCreate(ctx context.Context, fps []*models.VideoFingerprint) error
	GetByVideoID(ctx context.Context, videoID int64) ([]*models.VideoFingerprint, error)
	FindByPHash(ctx context.Context, phash string) ([]*models.VideoFingerprint, error)
	DeleteByVideoID(ctx context.Context, videoID int64) error
}
