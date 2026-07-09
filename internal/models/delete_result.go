// 文件: delete_result.go
// 职责: 定义DeleteResult实体

package models

// DeleteResult 删除结果
type DeleteResult struct {
	DeletedCount int     `json:"deleted_count"`
	DeletedSize  int64   `json:"deleted_size"`
	FailedCount  int     `json:"failed_count"`
	FailedVideos []int64 `json:"failed_videos,omitempty"`
}
