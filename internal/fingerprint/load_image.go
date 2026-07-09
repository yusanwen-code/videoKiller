// 文件: load_image.go
// 职责: 加载图片文件

package fingerprint

import (
	"fmt"
	"image"
	"os"
)

// loadImage 从文件路径加载图片
func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}
	return img, nil
}
