// 文件: app_delete_videos.go
// 职责: App.DeleteVideos方法

package api

import (
	"video-deduper/internal/models"
)

// DeleteVideos 删除指定视频
func (a *App) DeleteVideos(videoIDs []int64) (*models.DeleteResult, error) {
	return a.scanService.DeleteVideos(a.ctx, videoIDs)
}
