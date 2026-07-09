// 文件: calculate_phash.go
// 职责: 计算pHash

package fingerprint

import (
	"encoding/hex"
	"image"
)

// calculatePHash 计算图像pHash字符串（64位，16进制16字符）
func calculatePHash(img image.Image) (string, error) {
	resized := resizeImage(img, 32, 32)
	gray := toGray(resized)
	dct := dctTransform(gray, 32)

	// 取 8x8 低频系数
	var lowFreq [64]float64
	idx := 0
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			lowFreq[idx] = dct[i][j]
			idx++
		}
	}

	// 计算均值（包含 DC 分量）
	var sum float64
	for _, v := range lowFreq {
		sum += v
	}
	mean := sum / 64.0

	// 生成 64 位哈希
	var hash uint64
	for i, v := range lowFreq {
		if v >= mean {
			hash |= 1 << (63 - i)
		}
	}

	bytes := make([]byte, 8)
	for i := 0; i < 8; i++ {
		bytes[i] = byte(hash >> (56 - i*8))
	}

	return hex.EncodeToString(bytes), nil
}
