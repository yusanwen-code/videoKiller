// 文件: integration_test.go
// 职责: 端到端集成测试（使用内存 SQLite + Mock Scanner/Generator）

package service

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"video-deduper/internal/fingerprint"
	"video-deduper/internal/interfaces"
	"video-deduper/internal/matcher"
	"video-deduper/internal/models"
	"video-deduper/internal/recommender"
	"video-deduper/internal/storage"
)

type mockScanner struct{}

func (m *mockScanner) ScanDirectory(ctx context.Context, path string, recursive bool) ([]interfaces.VideoFile, error) {
	return []interfaces.VideoFile{
		{Path: filepath.Join(path, "video1.mp4"), Size: 1000000, MD5: "abc"},
		{Path: filepath.Join(path, "video2.mp4"), Size: 1050000, MD5: "def"},
		{Path: filepath.Join(path, "video3.mp4"), Size: 5000000, MD5: "ghi"},
	}, nil
}

func (m *mockScanner) ExtractMetadata(filePath string) (*interfaces.VideoMetadata, error) {
	meta := &interfaces.VideoMetadata{
		Duration: 60,
		Width:    1920,
		Height:   1080,
		Bitrate:  5000000,
		Codec:    "h264",
		FPS:      30,
	}
	if filePath == "video3.mp4" || filepath.Base(filePath) == "video3.mp4" {
		meta.Width = 640
		meta.Height = 360
		meta.Bitrate = 500000
	}
	return meta, nil
}

type mockGenerator struct{}

func (g *mockGenerator) Generate(ctx context.Context, video *models.Video, maxFrames int) ([]*models.VideoFingerprint, error) {
	var hash string
	switch video.FileName {
	case "video1.mp4":
		hash = "0000000000000000"
	case "video2.mp4":
		hash = "0000000000000001"
	case "video3.mp4":
		hash = "ffffffffffffffff"
	default:
		hash = "aaaaaaaaaaaaaaaa"
	}
	return []*models.VideoFingerprint{
		{VideoID: video.ID, FrameIndex: 0, Timestamp: 1.0, PHash: hash},
	}, nil
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&models.Video{},
		&models.VideoFingerprint{},
		&models.DuplicateGroup{},
		&models.DuplicateGroupItem{},
		&models.ScanRecord{},
		&models.Settings{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestEndToEndDuplicateDetection(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	videoRepo := storage.NewVideoRepository(db)
	fpRepo := storage.NewFingerprintRepository(db)
	groupRepo := storage.NewDuplicateGroupRepository(db)
	groupItemRepo := storage.NewDuplicateGroupItemRepository(db)
	scanRecordRepo := storage.NewScanRecordRepository(db)

	scanSvc := NewScanService(videoRepo, fpRepo, groupRepo, groupItemRepo, scanRecordRepo, &mockScanner{})
	dedupSvc := NewDedupService(videoRepo, fpRepo, groupRepo, groupItemRepo, &mockGenerator{}, matcher.NewMatcher())
	recSvc := NewRecommendService(groupRepo, groupItemRepo, videoRepo, recommender.NewRecommender())

	progress := make(chan interfaces.ScanProgress, 10)
	go func() {
		for range progress {
		}
	}()
	if err := scanSvc.ScanDirectory(ctx, "/test/videos", true, progress); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	close(progress)

	count, err := videoRepo.Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("expected 3 videos, got %d", count)
	}

	fpProgress := make(chan string, 10)
	go func() {
		for range fpProgress {
		}
	}()
	if err := dedupSvc.GenerateFingerprints(ctx, fpProgress); err != nil {
		t.Fatalf("generate fingerprints failed: %v", err)
	}
	close(fpProgress)

	fps, err := fpRepo.GetByVideoID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(fps) != 1 {
		t.Fatalf("expected 1 fingerprint for video 1, got %d", len(fps))
	}

	dedupProgress := make(chan string, 10)
	go func() {
		for range dedupProgress {
		}
	}()
	if err := dedupSvc.FindDuplicates(ctx, dedupProgress); err != nil {
		t.Fatalf("find duplicates failed: %v", err)
	}
	close(dedupProgress)

	groups, err := dedupSvc.GetGroups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 duplicate group, got %d", len(groups))
	}
	if len(groups[0].Items) != 2 {
		t.Fatalf("expected 2 items in group, got %d", len(groups[0].Items))
	}

	if err := recSvc.GenerateRecommendations(ctx); err != nil {
		t.Fatalf("generate recommendations failed: %v", err)
	}

	recommendations, err := recSvc.GetRecommendedDeletions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(recommendations) != 1 {
		t.Fatalf("expected 1 recommendation, got %d", len(recommendations))
	}
}

func TestHammingDistanceBetweenHashes(t *testing.T) {
	if got := fingerprint.HammingDistance("0000000000000000", "0000000000000001"); got != 1 {
		t.Errorf("expected distance 1, got %d", got)
	}
}
