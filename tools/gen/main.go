// 文件: main.go
// 职责: GORM-Gen代码生成入口

package main

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gen"
	"gorm.io/gorm"
	"video-deduper/internal/models"
)

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "./internal/storage/query",
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
	})

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	g.UseDB(db)
	g.ApplyBasic(
		&models.Video{},
		&models.VideoFingerprint{},
		&models.DuplicateGroup{},
		&models.DuplicateGroupItem{},
		&models.ScanRecord{},
		&models.Settings{},
	)
	g.Execute()
}
