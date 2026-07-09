// 文件: delete_recommendation_dto.go
// 职责: 定义DeleteRecommendationDTO数据传输对象

package models

// DeleteRecommendationDTO 删除推荐数据传输对象
type DeleteRecommendationDTO struct {
	VideoID     int64   `json:"video_id"`
	FilePath    string  `json:"file_path"`
	FileName    string  `json:"file_name"`
	FileSize    int64   `json:"file_size"`
	RetainScore float64 `json:"retain_score"`
	Reason      string  `json:"reason"`
	GroupID     int64   `json:"group_id"`
}
