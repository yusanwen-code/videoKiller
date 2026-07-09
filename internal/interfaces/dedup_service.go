// 文件: dedup_service.go
// 职责: 定义DedupService接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// DedupService 去重服务接口
type DedupService interface {
	GenerateFingerprints(ctx context.Context, progressChan chan<- string) error
	FindDuplicates(ctx context.Context, progressChan chan<- string) error
	GetGroups(ctx context.Context) ([]*models.DuplicateGroupDTO, error)
	GetGroupDetail(ctx context.Context, groupID int64) (*models.DuplicateGroupDTO, error)
}
