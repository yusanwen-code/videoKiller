// 文件: compare_fingerprints_test.go
// 职责: compareFingerprints测试

package matcher

import (
	"testing"

	"video-deduper/internal/models"
)

func TestCompareFingerprints(t *testing.T) {
	fp1 := []*models.VideoFingerprint{
		{VideoID: 1, PHash: "0000000000000000"},
		{VideoID: 1, PHash: "00000000000000ff"},
	}
	fp2 := []*models.VideoFingerprint{
		{VideoID: 2, PHash: "0000000000000000"},
		{VideoID: 2, PHash: "ffffffffffffffff"},
	}

	matched, total := compareFingerprints(fp1, fp2)
	if total != 2 {
		t.Errorf("expected total 2, got %d", total)
	}
	if matched != 1 {
		t.Errorf("expected matched 1, got %d", matched)
	}
}

func TestCalculateSimilarity(t *testing.T) {
	m := &matcher{}
	fp1 := []*models.VideoFingerprint{{VideoID: 1, PHash: "0000000000000000"}}
	fp2 := []*models.VideoFingerprint{{VideoID: 2, PHash: "0000000000000000"}}
	fp3 := []*models.VideoFingerprint{{VideoID: 3, PHash: "ffffffffffffffff"}}

	if sim := m.CalculateSimilarity(fp1, fp2); sim != 1.0 {
		t.Errorf("identical hash should have similarity 1.0, got %f", sim)
	}
	if sim := m.CalculateSimilarity(fp1, fp3); sim != 0.0 {
		t.Errorf("completely different hash should have similarity 0.0, got %f", sim)
	}
}
