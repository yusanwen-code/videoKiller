// 文件: resize_image.go
// 职责: 缩放图片

package fingerprint

import (
	"image"
	"github.com/nfnt/resize"
)

// resizeImage 将图片缩放为指定尺寸
func resizeImage(img image.Image, width, height uint) image.Image {
	return resize.Resize(width, height, img, resize.Lanczos3)
}

// toGray 将图片转换为灰度矩阵
func toGray(img image.Image) [][]float64 {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	gray := make([][]float64, h)
	for y := 0; y < h; y++ {
		gray[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			gray[y][x] = float64(r)*0.299 + float64(g)*0.587 + float64(b)*0.114
		}
	}
	return gray
}
