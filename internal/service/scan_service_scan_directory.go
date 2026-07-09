// 文件: scan_service_scan_directory.go
// 职责: ScanService.ScanDirectory方法

package service

import (
	"context"
	"path/filepath"
	"video-deduper/internal/interfaces"
	"video-deduper/internal/models"
)

// ScanDirectory 扫描指定目录
func (s *scanService) ScanDirectory(ctx context.Context, path string, recursive bool, progressChan chan<- interfaces.ScanProgress) error {
	ctx, cancel := context.WithCancel(ctx)
	s.cancelFn = cancel
	defer cancel()

	videoFiles, err := s.scanner.ScanDirectory(ctx, path, recursive)
	if err != nil {
		return err
	}

	total := len(videoFiles)
	processed := 0

	record := &models.ScanRecord{
		Directory: path,
		Recursive: recursive,
		Status:    "running",
	}
	_ = s.scanRecordRepo.Create(ctx, record)

	for _, file := range videoFiles {
		select {
		case <-ctx.Done():
			record.Status = "cancelled"
			return ctx.Err()
		default:
		}

		existing, _ := s.videoRepo.GetByPath(ctx, file.Path)
		meta, err := s.scanner.ExtractMetadata(file.Path)
		if err != nil {
			progressChan <- interfaces.ScanProgress{
				Total: total, Processed: processed,
				Current: file.Path, Status: "error", Error: err.Error(),
			}
			continue
		}

		video := &models.Video{
			FilePath: file.Path,
			FileName: filepath.Base(file.Path),
			FileSize: file.Size,
			FileHash: file.MD5,
			Duration: meta.Duration,
			Width:    meta.Width,
			Height:   meta.Height,
			Bitrate:  meta.Bitrate,
			Codec:    meta.Codec,
			FPS:      meta.FPS,
		}

		if existing != nil {
			video.ID = existing.ID
			if err := s.videoRepo.Update(ctx, video); err != nil {
				progressChan <- interfaces.ScanProgress{
					Total: total, Processed: processed,
					Current: file.Path, Status: "error", Error: err.Error(),
				}
				continue
			}
			_ = s.fingerprintRepo.DeleteByVideoID(ctx, video.ID)
		} else {
			if err := s.videoRepo.Create(ctx, video); err != nil {
				progressChan <- interfaces.ScanProgress{
					Total: total, Processed: processed,
					Current: file.Path, Status: "error", Error: err.Error(),
				}
				continue
			}
		}

		processed++
		progressChan <- interfaces.ScanProgress{
			Total: total, Processed: processed,
			Current: file.Path, Status: "metadata_done",
		}
	}

	record.VideoCount = processed
	record.Status = "completed"
	_ = s.scanRecordRepo.Update(ctx, record)
	return nil
}
