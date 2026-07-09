// 文件: sort_by_priority.go
// 职责: 按优先级排序

package recommender

import (
	"sort"
	"video-deduper/internal/models"
)

// sortByPriority 按保留分数降序排序
func sortByPriority(videos []*models.Video) {
	sort.Slice(videos, func(i, j int) bool {
		return calculateRetainScore(videos[i]) > calculateRetainScore(videos[j])
	})
}
