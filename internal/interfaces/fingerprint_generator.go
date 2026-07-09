// 文件: fingerprint_generator.go
// 职责: 定义FingerprintGenerator接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// FingerprintGenerator 指纹生成接口
type FingerprintGenerator interface {
	Generate(ctx context.Context, video *models.Video, maxFrames int) ([]*models.VideoFingerprint, error)
}
