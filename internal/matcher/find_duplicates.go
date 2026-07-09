// 文件: find_duplicates.go
// 职责: matcher.FindDuplicates方法

package matcher

import (
	"context"
	"video-deduper/internal/models"
)

// FindDuplicates 查找重复视频，返回分组列表及每个分组包含的视频ID列表
func (m *matcher) FindDuplicates(ctx context.Context, videos []*models.Video, fingerprints []*models.VideoFingerprint) ([]*models.DuplicateGroup, [][]int64, error) {
	fpsByVideo := make(map[int64][]*models.VideoFingerprint)
	for _, fp := range fingerprints {
		fpsByVideo[fp.VideoID] = append(fpsByVideo[fp.VideoID], fp)
	}

	similarityMatrix := make(map[[2]int64]float64)
	for i, a := range videos {
		for j, b := range videos {
			if i >= j {
				continue
			}
			fpsA := fpsByVideo[a.ID]
			fpsB := fpsByVideo[b.ID]
			if len(fpsA) == 0 || len(fpsB) == 0 {
				continue
			}
			sim := m.CalculateSimilarity(fpsA, fpsB)
			if sim >= 0.8 {
				similarityMatrix[[2]int64{a.ID, b.ID}] = sim
			}
		}
	}

	groups, members := clusterGroups(videos, similarityMatrix, 0.8)
	return groups, members, nil
}
