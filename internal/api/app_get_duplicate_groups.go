// 文件: app_get_duplicate_groups.go
// 职责: App.GetDuplicateGroups方法

package api

import (
	"video-deduper/internal/models"
)

// GetDuplicateGroups 获取所有重复分组
func (a *App) GetDuplicateGroups() ([]*models.DuplicateGroupDTO, error) {
	return a.dedupService.GetGroups(a.ctx)
}
