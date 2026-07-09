// 文件: calculate_similarity.go
// 职责: matcher.CalculateSimilarity方法

package matcher

import "video-deduper/internal/models"

// CalculateSimilarity 计算两组指纹的相似度
func (m *matcher) CalculateSimilarity(fp1, fp2 []*models.VideoFingerprint) float64 {
	matched, total := compareFingerprints(fp1, fp2)
	if total == 0 {
		return 0
	}
	return float64(matched) / float64(total)
}
