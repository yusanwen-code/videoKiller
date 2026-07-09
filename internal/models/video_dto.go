// 文件: video_dto.go
// 职责: 定义VideoDTO数据传输对象

package models

// VideoDTO 视频数据传输对象
type VideoDTO struct {
	ID           int64   `json:"id"`
	FilePath     string  `json:"file_path"`
	FileName     string  `json:"file_name"`
	FileSize     int64   `json:"file_size"`
	FileHash     string  `json:"file_hash"`
	Duration     float64 `json:"duration"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Bitrate      int64   `json:"bitrate"`
	Codec        string  `json:"codec"`
	FPS          float64 `json:"fps"`
	Resolution   string  `json:"resolution"`
	HasThumbnail bool    `json:"has_thumbnail"`
}
