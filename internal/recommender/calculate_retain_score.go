// 文件: calculate_retain_score.go
// 职责: 计算保留分数

package recommender

import "video-deduper/internal/models"

// calculateRetainScore 计算视频保留分数（越高越值得保留）
func calculateRetainScore(video *models.Video) float64 {
	return calculateQualityScore(video)
}
