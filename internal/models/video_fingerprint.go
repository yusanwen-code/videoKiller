// 文件: video_fingerprint.go
// 职责: 定义VideoFingerprint实体

package models

// VideoFingerprint 视频指纹实体
type VideoFingerprint struct {
	ID         int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	VideoID    int64   `gorm:"not null;index:idx_fingerprint_video_id" json:"video_id"`
	FrameIndex int     `gorm:"not null" json:"frame_index"`
	Timestamp  float64 `gorm:"not null" json:"timestamp"`
	PHash      string  `gorm:"column:phash;type:text;not null;index:idx_fingerprint_phash" json:"phash"`
}

// TableName 返回表名
func (VideoFingerprint) TableName() string {
	return "video_fingerprints"
}
