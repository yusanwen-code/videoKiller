// 文件: cluster_groups.go
// 职责: 对重复视频进行聚类分组

package matcher

import (
	"video-deduper/internal/models"
)

// clusterGroups 根据相似度矩阵将视频聚类为重复分组
func clusterGroups(videos []*models.Video, similarityMatrix map[[2]int64]float64, threshold float64) ([]*models.DuplicateGroup, [][]int64) {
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
	var members [][]int64
	for _, membersVideos := range groups {
		if len(membersVideos) < 2 {
			continue
		}
		var totalSize int64
		for _, v := range membersVideos {
			totalSize += v.FileSize
		}
		result = append(result, &models.DuplicateGroup{
			VideoCount: len(membersVideos),
			TotalSize:  totalSize,
			Similarity: 0.99,
			Status:     "pending",
		})

		ids := make([]int64, 0, len(membersVideos))
		for _, v := range membersVideos {
			ids = append(ids, v.ID)
		}
		members = append(members, ids)
	}
	return result, members
}
