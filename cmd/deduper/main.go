// 文件: main.go
// 职责: 应用入口

package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"video-deduper/frontend"
	appwire "video-deduper/wire"
)

func main() {
	app, err := appwire.InitializeApp()
	if err != nil {
		log.Fatal("failed to initialize app: ", err)
	}

	wailsApp := application.New(application.Options{
		Name:        "VideoDeduper",
		Description: "智能视频去重工具",
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontend.Assets),
		},
		Services: []application.Service{
			application.NewService(app),
		},
	})

	wailsApp.NewWebviewWindowWithOptions(application.WebviewWindowOptions{
		Title:     "Video Deduper",
		Width:     1280,
		Height:    800,
		MinWidth:  800,
		MinHeight: 600,
		Centered:  true,
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
