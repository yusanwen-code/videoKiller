// 文件: app_generate_recommendations.go
// 职责: App.GenerateRecommendations方法

package api

// GenerateRecommendations 生成删除推荐
func (a *App) GenerateRecommendations() error {
	return a.recommendService.GenerateRecommendations(a.ctx)
}
