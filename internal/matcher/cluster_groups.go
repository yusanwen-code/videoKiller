// 文件: cluster_groups.go
// 职责: 对重复视频进行聚类分组

package matcher

import (
	"video-deduper/internal/models"
)

// clusterGroups 根据相似度矩阵将视频聚类为重复分组
func clusterGroups(videos []*models.Video, similarityMatrix map[[2]int64]float64, threshold float64) []*models.DuplicateGroup {
	parent := make(map[int64]int64)
	for _, v := range videos {
		parent[v.ID] = v.ID
	}

	var find func(int64) int64
	find = func(id int64) int64 {
		if parent[id] != id {
			parent[id] = find(parent[id])
		}
		return parent[id]
	}
	union := func(a, b int64) {
		pa, pb := find(a), find(b)
		if pa != pb {
			parent[pa] = pb
		}
	}

	for pair, sim := range similarityMatrix {
		if sim >= threshold {
			union(pair[0], pair[1])
		}
	}

	groups := make(map[int64][]*models.Video)
	for _, video := range videos {
		root := find(video.ID)
		groups[root] = append(groups[root], video)
	}

	var result []*models.DuplicateGroup
	for _, members := range groups {
		if len(members) < 2 {
			continue
		}
		var totalSize int64
		for _, v := range members {
			totalSize += v.FileSize
		}
		result = append(result, &models.DuplicateGroup{
			VideoCount: len(members),
			TotalSize:  totalSize,
			Similarity: 0.99,
			Status:     "pending",
		})
	}
	return result
}
