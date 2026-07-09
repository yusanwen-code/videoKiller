// 文件: settings.go
// 职责: 定义Settings实体

package models

// Settings 应用设置
type Settings struct {
	ID                int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	PhashThreshold    float64 `gorm:"not null;default:0.9" json:"phash_threshold"`
	DurationTolerance float64 `gorm:"not null;default:0.1" json:"duration_tolerance"`
	FileSizeTolerance float64 `gorm:"not null;default:0.2" json:"file_size_tolerance"`
	MaxFramesPerVideo int     `gorm:"not null;default:10" json:"max_frames_per_video"`
	ScanConcurrency   int     `gorm:"not null;default:4" json:"scan_concurrency"`
}

// TableName 返回表名
func (Settings) TableName() string {
	return "settings"
}
