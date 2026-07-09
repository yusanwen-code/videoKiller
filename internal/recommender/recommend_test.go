// 文件: recommend_test.go
// 职责: Recommend测试

package recommender

import (
	"context"
	"testing"

	"video-deduper/internal/models"
)

func TestRecommend(t *testing.T) {
	r := &recommender{}
	group := &models.DuplicateGroup{ID: 1}
	items := []*models.DuplicateGroupItem{
		{ID: 1, VideoID: 1},
		{ID: 2, VideoID: 2},
	}
	videos := []*models.Video{
		{ID: 1, Width: 1920, Height: 1080, Bitrate: 5000000},
		{ID: 2, Width: 640, Height: 360, Bitrate: 500000},
	}

	recommended, err := r.Recommend(context.Background(), group, items, videos)
	if err != nil {
		t.Fatal(err)
	}
	if len(recommended) != 1 {
		t.Fatalf("expected 1 recommendation, got %d", len(recommended))
	}
	if recommended[0].VideoID != 2 {
		t.Errorf("expected recommend video 2 (lower quality), got %d", recommended[0].VideoID)
	}
	if !recommended[0].IsRecommended {
		t.Error("recommended item should be marked as recommended")
	}
}
