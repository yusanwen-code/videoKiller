// 文件: scan_service.go
// 职责: 定义ScanService接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// ScanService 扫描服务接口
type ScanService interface {
	ScanDirectory(ctx context.Context, path string, recursive bool, progressChan chan<- ScanProgress) error
	CancelScan() error
	GetHistory(ctx context.Context) ([]models.ScanRecord, error)
	DeleteVideos(ctx context.Context, videoIDs []int64) (*models.DeleteResult, error)
	RestoreVideos(ctx context.Context, videoIDs []int64) error
	EmptyTrash(ctx context.Context) error
	GetStorageStats(ctx context.Context) (*models.StorageStats, error)
	GetVideoByID(ctx context.Context, id int64) (*models.Video, error)
	GetThumbnail(ctx context.Context, videoID int64, timestamp float64) (string, error)
}

// ScanProgress 扫描进度
type ScanProgress struct {
	Total     int    `json:"total"`
	Processed int    `json:"processed"`
	Current   string `json:"current"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
}
