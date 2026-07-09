// 文件: hamming_distance.go
// 职责: 计算汉明距离

package fingerprint

import (
	"encoding/hex"
	"math/bits"
)

// HammingDistance 计算两个pHash字符串的汉明距离
func HammingDistance(hash1, hash2 string) int {
	if len(hash1) != len(hash2) {
		// 长度不一致时按最大距离处理
		return max(len(hash1), len(hash2)) * 4
	}

	b1, err1 := hex.DecodeString(hash1)
	b2, err2 := hex.DecodeString(hash2)
	if err1 != nil || err2 != nil {
		return max(len(hash1), len(hash2)) * 4
	}

	distance := 0
	for i := 0; i < len(b1) && i < len(b2); i++ {
		distance += bits.OnesCount8(b1[i] ^ b2[i])
	}

	// 补齐长度差异部分
	if len(b1) > len(b2) {
		for i := len(b2); i < len(b1); i++ {
			distance += bits.OnesCount8(b1[i])
		}
	} else if len(b2) > len(b1) {
		for i := len(b1); i < len(b2); i++ {
			distance += bits.OnesCount8(b2[i])
		}
	}

	return distance
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
