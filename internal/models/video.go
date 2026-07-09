// 文件: video.go
// 职责: 定义Video实体

package models

import "time"

// Video 视频文件实体
type Video struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	FilePath  string    `gorm:"type:text;not null;uniqueIndex:idx_video_path" json:"file_path"`
	FileName  string    `gorm:"type:text;not null" json:"file_name"`
	FileSize  int64     `gorm:"not null" json:"file_size"`
	FileHash  string    `gorm:"type:text" json:"file_hash"`
	Duration  float64   `gorm:"index:idx_video_duration" json:"duration"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Bitrate   int64     `json:"bitrate"`
	Codec     string    `gorm:"type:text" json:"codec"`
	FPS       float64   `json:"fps"`
	Status    string    `gorm:"type:text;not null;default:'active'" json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 返回表名
func (Video) TableName() string {
	return "videos"
}
