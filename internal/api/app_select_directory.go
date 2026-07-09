// 文件: app_select_directory.go
// 职责: App.SelectDirectory方法

package api

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// SelectDirectory 打开目录选择对话框
func (a *App) SelectDirectory() (string, error) {
	return application.OpenFileDialogWithOptions(&application.OpenFileDialogOptions{
		Title:                "选择视频目录",
		CanChooseDirectories: true,
		CanChooseFiles:       false,
	}).PromptForSingleSelection()
}
