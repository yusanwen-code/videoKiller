// 文件: walk_directory.go
// 职责: 遍历目录

package scanner

import (
	"context"
	"io/fs"
	"path/filepath"
)

// walkDirectory 遍历目录返回所有视频文件路径
func walkDirectory(ctx context.Context, root string, recursive bool) ([]string, error) {
	var files []string
	walker := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if d.IsDir() {
			if !recursive && path != root {
				return filepath.SkipDir
			}
			return nil
		}

		if filterVideoFiles(path) {
			files = append(files, path)
		}
		return nil
	}

	if err := filepath.WalkDir(root, walker); err != nil {
		return nil, err
	}
	return files, nil
}
