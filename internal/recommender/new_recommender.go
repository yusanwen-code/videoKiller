// 文件: new_recommender.go
// 职责: recommender构造函数

package recommender

import "video-deduper/internal/interfaces"

// NewRecommender 创建推荐器实例
func NewRecommender() interfaces.Recommender {
	return &recommender{}
}
