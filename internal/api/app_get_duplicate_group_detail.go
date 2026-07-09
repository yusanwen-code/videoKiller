// 文件: app_get_duplicate_group_detail.go
// 职责: App.GetDuplicateGroupDetail方法

package api

import (
	"video-deduper/internal/models"
)

// GetDuplicateGroupDetail 获取重复分组详情
func (a *App) GetDuplicateGroupDetail(groupID int64) (*models.DuplicateGroupDTO, error) {
	return a.dedupService.GetGroupDetail(a.ctx, groupID)
}
