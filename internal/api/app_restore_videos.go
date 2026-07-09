// 文件: app_restore_videos.go
// 职责: App.RestoreVideos方法

package api

// RestoreVideos 恢复已删除视频
func (a *App) RestoreVideos(videoIDs []int64) error {
	return a.scanService.RestoreVideos(a.ctx, videoIDs)
}
