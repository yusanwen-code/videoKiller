// 文件: matcher.go
// 职责: 定义Matcher接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// Matcher 重复检测接口
type Matcher interface {
	FindDuplicates(ctx context.Context, videos []*models.Video, fingerprints []*models.VideoFingerprint) (groups []*models.DuplicateGroup, members [][]int64, err error)
	CalculateSimilarity(fp1, fp2 []*models.VideoFingerprint) float64
}
