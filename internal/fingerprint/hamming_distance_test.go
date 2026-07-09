// 文件: hamming_distance_test.go
// 职责: HammingDistance测试

package fingerprint

import "testing"

func TestHammingDistance(t *testing.T) {
	tests := []struct {
		hash1    string
		hash2    string
		expected int
	}{
		{"0000000000000000", "0000000000000000", 0},
		{"0000000000000000", "ffffffffffffffff", 64},
		{"0000000000000001", "0000000000000000", 1},
		{"8000000000000000", "0000000000000000", 1},
	}

	for _, tt := range tests {
		got := HammingDistance(tt.hash1, tt.hash2)
		if got != tt.expected {
			t.Errorf("HammingDistance(%s, %s) = %d, want %d", tt.hash1, tt.hash2, got, tt.expected)
		}
	}
}
