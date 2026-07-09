// 文件: calculate_video_hash_test.go
// 职责: CalculateVideoHash测试

package utils

import (
	"os"
	"testing"
)

func TestCalculateVideoHash(t *testing.T) {
	content := []byte("test video content")
	tmp, err := os.CreateTemp("", "video-deduper-hash-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(content); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	hash, err := CalculateVideoHash(tmp.Name())
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" {
		t.Error("expected non-empty hash")
	}

	hash2, err := CalculateVideoHash(tmp.Name())
	if err != nil {
		t.Fatal(err)
	}
	if hash != hash2 {
		t.Error("same file should produce same hash")
	}
}
