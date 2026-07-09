// 文件: app_open_video_in_folder.go
// 职责: App.OpenVideoInFolder方法

package api

import (
	"os/exec"
	"runtime"
)

// OpenVideoInFolder 在文件夹中打开视频
func (a *App) OpenVideoInFolder(filePath string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "explorer"
		args = []string{"/select,", filePath}
	case "darwin":
		cmd = "open"
		args = []string{"-R", filePath}
	default:
		cmd = "xdg-open"
		args = []string{filePath}
	}

	return exec.Command(cmd, args...).Start()
}
