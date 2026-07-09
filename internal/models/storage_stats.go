// 文件: storage_stats.go
// 职责: 定义StorageStats实体

package models

// StorageStats 存储统计
type StorageStats struct {
	TotalVideos    int64 `json:"total_videos"`
	TotalSize      int64 `json:"total_size"`
	DuplicateCount int64 `json:"duplicate_count"`
	DuplicateSize  int64 `json:"duplicate_size"`
	TrashSize      int64 `json:"trash_size"`
	SpaceSaved     int64 `json:"space_saved"`
}
