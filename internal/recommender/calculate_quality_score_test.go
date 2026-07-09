// 文件: calculate_quality_score_test.go
// 职责: calculateQualityScore测试

package recommender

import (
	"testing"

	"video-deduper/internal/models"
)

func TestCalculateQualityScore(t *testing.T) {
	low := &models.Video{Width: 640, Height: 360, Bitrate: 500000, Duration: 60}
	high := &models.Video{Width: 1920, Height: 1080, Bitrate: 5000000, Duration: 60}

	lowScore := calculateQualityScore(low)
	highScore := calculateQualityScore(high)
	if highScore <= lowScore {
		t.Errorf("high quality video should have higher score: low=%f, high=%f", lowScore, highScore)
	}
}
