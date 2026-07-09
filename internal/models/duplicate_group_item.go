// 文件: duplicate_group_item.go
// 职责: 定义DuplicateGroupItem实体

package models

// DuplicateGroupItem 重复分组项
type DuplicateGroupItem struct {
	ID            int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupID       int64   `gorm:"not null;index:idx_dgi_group_id" json:"group_id"`
	VideoID       int64   `gorm:"not null;index:idx_dgi_video_id" json:"video_id"`
	RetainScore   float64 `json:"retain_score"`
	IsRecommended bool    `gorm:"not null;default:false" json:"is_recommended"`
	Reason        string  `gorm:"type:text" json:"reason"`
}

// TableName 返回表名
func (DuplicateGroupItem) TableName() string {
	return "duplicate_group_items"
}
