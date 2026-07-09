// 文件: duplicate_group_dto.go
// 职责: 定义DuplicateGroupDTO数据传输对象

package models

// DuplicateGroupDTO 重复分组数据传输对象
type DuplicateGroupDTO struct {
	ID         int64                `json:"id"`
	VideoCount int                  `json:"video_count"`
	TotalSize  int64                `json:"total_size"`
	Similarity float64              `json:"similarity"`
	Status     string               `json:"status"`
	Items      []DuplicateGroupItem `json:"items"`
}
