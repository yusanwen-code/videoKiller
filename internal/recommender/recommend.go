// 文件: recommend.go
// 职责: recommender.Recommend方法

package recommender

import (
	"context"
	"fmt"
	"sort"
	"video-deduper/internal/models"
)

// Recommend 对重复分组生成删除推荐
func (r *recommender) Recommend(ctx context.Context, group *models.DuplicateGroup, items []*models.DuplicateGroupItem, videos []*models.Video) ([]*models.DuplicateGroupItem, error) {
	if len(items) < 2 || len(videos) < 2 {
		return nil, fmt.Errorf("not enough items to recommend")
	}

	videoByID := make(map[int64]*models.Video)
	for _, v := range videos {
		videoByID[v.ID] = v
	}

	sort.Slice(items, func(i, j int) bool {
		vi := videoByID[items[i].VideoID]
		vj := videoByID[items[j].VideoID]
		if vi == nil || vj == nil {
			return false
		}
		return calculateRetainScore(vi) > calculateRetainScore(vj)
	})

	for i, item := range items {
		video := videoByID[item.VideoID]
		if video == nil {
			continue
		}
		item.RetainScore = calculateRetainScore(video)
		item.IsRecommended = i > 0
		if item.IsRecommended {
			item.Reason = fmt.Sprintf("画质较低: %dx%d, %.2f Mbps", video.Width, video.Height, float64(video.Bitrate)/1000000)
		}
	}

	return items[1:], nil
}
