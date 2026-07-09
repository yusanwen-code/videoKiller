// 文件: compare_fingerprints.go
// 职责: 比较两组指纹

package matcher

import (
	"video-deduper/internal/fingerprint"
	"video-deduper/internal/models"
)

// compareFingerprints 比较两组指纹的相似匹配数
func compareFingerprints(fp1, fp2 []*models.VideoFingerprint) (matched int, total int) {
	if len(fp1) == 0 || len(fp2) == 0 {
		return 0, 0
	}

	threshold := 5
	total = len(fp1)
	for _, a := range fp1 {
		for _, b := range fp2 {
			if a.VideoID == b.VideoID {
				continue
			}
			if fingerprint.HammingDistance(a.PHash, b.PHash) <= threshold {
				matched++
				break
			}
		}
	}
	return matched, total
}
