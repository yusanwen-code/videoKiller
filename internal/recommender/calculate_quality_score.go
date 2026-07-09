// 文件: calculate_quality_score.go
// 职责: 计算视频质量分

package recommender

import "video-deduper/internal/models"

// calculateQualityScore 计算视频质量分数（分辨率、码率、时长综合）
func calculateQualityScore(video *models.Video) float64 {
	resolution := video.Width * video.Height
	score := float64(resolution)*0.0001 + float64(video.Bitrate)*0.000001
	if video.Duration > 0 {
		score += video.Duration * 0.01
	}
	return score
}
