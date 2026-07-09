// 文件: duplicate_group.go
// 职责: 定义DuplicateGroup实体

package models

import "time"

// DuplicateGroup 重复视频分组
type DuplicateGroup struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	VideoCount int       `gorm:"not null" json:"video_count"`
	TotalSize  int64     `gorm:"not null" json:"total_size"`
	Similarity float64   `gorm:"not null" json:"similarity"`
	Status     string    `gorm:"type:text;not null;default:'pending'" json:"status"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 返回表名
func (DuplicateGroup) TableName() string {
	return "duplicate_groups"
}
