// 文件: dct_transform.go
// 职责: DCT变换

package fingerprint

import "math"

// dctTransform 对灰度矩阵执行DCT变换并返回8x8低频系数
func dctTransform(gray [][]float64, size int) [][]float64 {
	result := make([][]float64, 8)
	for i := 0; i < 8; i++ {
		result[i] = make([]float64, 8)
		for j := 0; j < 8; j++ {
			sum := 0.0
			for x := 0; x < size; x++ {
				for y := 0; y < size; y++ {
					sum += gray[x][y] *
						math.Cos((2*float64(x)+1)*float64(i)*math.Pi/(2*float64(size))) *
						math.Cos((2*float64(y)+1)*float64(j)*math.Pi/(2*float64(size)))
				}
			}
			ci := 1.0
			cj := 1.0
			if i == 0 {
				ci = 1 / math.Sqrt(2)
			}
			if j == 0 {
				cj = 1 / math.Sqrt(2)
			}
			result[i][j] = sum * ci * cj * 2 / float64(size)
		}
	}
	return result
}
