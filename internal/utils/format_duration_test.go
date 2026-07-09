// 文件: format_duration_test.go
// 职责: FormatDuration测试

package utils

import "testing"

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		seconds  float64
		expected string
	}{
		{0, "00:00"},
		{30, "00:30"},
		{60, "01:00"},
		{90, "01:30"},
		{3661, "01:01:01"},
	}

	for _, tt := range tests {
		got := FormatDuration(tt.seconds)
		if got != tt.expected {
			t.Errorf("FormatDuration(%f) = %s, want %s", tt.seconds, got, tt.expected)
		}
	}
}
