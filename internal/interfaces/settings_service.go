// 文件: settings_service.go
// 职责: 定义SettingsService接口

package interfaces

import (
	"context"
	"video-deduper/internal/models"
)

// SettingsService 设置服务接口
type SettingsService interface {
	Get(ctx context.Context) (*models.Settings, error)
	Save(ctx context.Context, settings *models.Settings) error
}
