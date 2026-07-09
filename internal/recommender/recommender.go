// 文件: recommender.go
// 职责: 定义recommender结构体

package recommender

import "video-deduper/internal/interfaces"

// recommender 推荐实现
type recommender struct{}

// 确保实现接口
var _ interfaces.Recommender = (*recommender)(nil)
