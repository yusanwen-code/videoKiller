// 文件: scan_record.go
// 职责: 定义ScanRecord实体

package models

import "time"

// ScanRecord 扫描记录
type ScanRecord struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Directory  string    `gorm:"type:text;not null" json:"directory"`
	Recursive  bool      `gorm:"not null;default:true" json:"recursive"`
	VideoCount int       `gorm:"not null;default:0" json:"video_count"`
	Status     string    `gorm:"type:text;not null;default:'running'" json:"status"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 返回表名
func (ScanRecord) TableName() string {
	return "scan_records"
}
