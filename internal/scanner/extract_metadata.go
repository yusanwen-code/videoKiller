// 文件: extract_metadata.go
// 职责: scanner.ExtractMetadata方法

package scanner

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"

	"video-deduper/internal/interfaces"
)

type ffprobeStream struct {
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	CodecName  string  `json:"codec_name"`
	RFrameRate string  `json:"r_frame_rate"`
}

type ffprobeFormat struct {
	Duration string `json:"duration"`
	BitRate  string `json:"bit_rate"`
}

type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  ffprobeFormat   `json:"format"`
}

// ExtractMetadata 使用 ffprobe 提取视频元数据
func (s *scanner) ExtractMetadata(filePath string) (*interfaces.VideoMetadata, error) {
	cmd := exec.Command(
		"ffprobe",
		"-v", "error",
		"-show_streams",
		"-show_format",
		"-print_format", "json",
		filePath,
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	var probe ffprobeOutput
	if err := json.Unmarshal(out, &probe); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	var videoStream *ffprobeStream
	for i := range probe.Streams {
		if probe.Streams[i].Width > 0 && probe.Streams[i].Height > 0 {
			videoStream = &probe.Streams[i]
			break
		}
	}
	if videoStream == nil {
		return nil, fmt.Errorf("no video stream found")
	}

	duration, _ := strconv.ParseFloat(probe.Format.Duration, 64)
	bitrate, _ := strconv.ParseInt(probe.Format.BitRate, 10, 64)
	fps := parseFrameRate(videoStream.RFrameRate)

	return &interfaces.VideoMetadata{
		Duration: duration,
		Width:    videoStream.Width,
		Height:   videoStream.Height,
		Bitrate:  bitrate,
		Codec:    videoStream.CodecName,
		FPS:      fps,
	}, nil
}

func parseFrameRate(r string) float64 {
	parts := splitFraction(r)
	if len(parts) != 2 {
		return 0
	}
	n, _ := strconv.ParseFloat(parts[0], 64)
	d, _ := strconv.ParseFloat(parts[1], 64)
	if d == 0 {
		return 0
	}
	return n / d
}

func splitFraction(s string) []string {
	for i, c := range s {
		if c == '/' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}
