// 文件: app_get_video_thumbnail.go
// 职责: App.GetVideoThumbnail方法

package api

// GetVideoThumbnail 获取视频缩略图
func (a *App) GetVideoThumbnail(videoID int64, timestamp float64) (string, error) {
	return a.scanService.GetThumbnail(a.ctx, videoID, timestamp)
}
