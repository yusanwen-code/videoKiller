// 文件: calculate_phash.go
// 职责: 计算pHash

package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
)

// calculatePHash 计算图像pHash字符串
func calculatePHash(img image.Image) (string, error) {
	resized := resizeImage(img, 32, 32)
	gray := toGray(resized)
	dct := dctTransform(gray, 32)
	hash := sha256.Sum256([]byte(fmt.Sprintf("%v", dct)))
	return hex.EncodeToString(hash[:]), nil
}
