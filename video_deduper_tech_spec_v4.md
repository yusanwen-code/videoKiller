# 视频去重工具技术方案 (v4 - Wire DI + 单文件协议)

> 目标：宁可少删除，也要确定视频重复。对同视频多画质版本，优先推荐删除画质低、占用空间小的。
> 技术栈：Go + Wire + GORM + GORM-Gen + Wails v3 + React + SQLite
> 编码规范：一函数一文件、一实体一文件（严格单文件协议）

---

## 一、单文件协议（编码规范）

### 1.1 协议定义

```
┌─────────────────────────────────────────────────────────────────┐
│                     单文件协议 (Single File Protocol)              │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  规则1: 一函数一文件                                              │
│    - 每个Go文件只包含一个导出函数或一个方法                        │
│    - 文件名 = 函数名/方法名的小写蛇形命名                           │
│    - 示例: func CalculateSimilarity() → calculate_similarity.go   │
│                                                                  │
│  规则2: 一实体一文件                                              │
│    - 每个struct/interface单独一个文件                              │
│    - 文件名 = 实体名的小写蛇形命名                                 │
│    - 示例: type Video struct{} → video.go                         │
│                                                                  │
│  规则3: 构造函数单独文件                                           │
│    - 每个struct的New构造函数单独一个文件                             │
│    - 文件名 = new_ + 实体名的小写蛇形命名                            │
│    - 示例: func NewVideo() → new_video.go                         │
│                                                                  │
│  规则4: 常量/变量单独文件                                          │
│    - 全局常量 → constants.go (或按域拆分)                          │
│    - 全局变量 → 不允许（使用Wire DI注入）                            │
│                                                                  │
│  规则5: 测试文件一一对应                                          │
│    - xxx.go → xxx_test.go                                         │
│    - 覆盖率要求: 核心逻辑 ≥ 80%                                    │
│                                                                  │
│  规则6: 包内文件组织                                               │
│    - 按功能域分包，包内文件按字母排序                               │
│    - 禁止包内循环依赖（Wire编译时检测）                             │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 1.2 目录结构示例（单文件协议）

```
project/
├── cmd/
│   └── deduper/
│       └── main.go                    # 唯一入口，仅做wire.Build调用
│
├── internal/
│   ├── models/                        # 实体定义（一实体一文件）
│   │   ├── video.go                   # type Video struct
│   │   ├── video_fingerprint.go       # type VideoFingerprint struct
│   │   ├── duplicate_group.go         # type DuplicateGroup struct
│   │   ├── duplicate_group_item.go    # type DuplicateGroupItem struct
│   │   ├── scan_record.go             # type ScanRecord struct
│   │   ├── settings.go                # type Settings struct
│   │   └── storage_stats.go           # type StorageStats struct
│   │
│   ├── interfaces/                    # 接口定义（一接口一文件）
│   │   ├── scanner.go                 # type Scanner interface
│   │   ├── fingerprint_generator.go   # type FingerprintGenerator interface
│   │   ├── matcher.go                 # type Matcher interface
│   │   ├── recommender.go             # type Recommender interface
│   │   ├── video_repository.go        # type VideoRepository interface
│   │   ├── fingerprint_repository.go    # type FingerprintRepository interface
│   │   ├── duplicate_group_repository.go
│   │   ├── duplicate_group_item_repository.go
│   │   └── scan_service.go            # type ScanService interface
│   │
│   ├── scanner/                       # 扫描模块
│   │   ├── scanner.go                 # type Scanner interface
│   │   ├── new_scanner.go             # func NewScanner() Scanner
│   │   ├── scan_directory.go          # func (s *scanner) ScanDirectory()
│   │   ├── extract_metadata.go        # func (s *scanner) ExtractMetadata()
│   │   ├── walk_directory.go          # func walkDirectory()
│   │   ├── filter_video_files.go      # func filterVideoFiles()
│   │   ├── get_file_info.go           # func getFileInfo()
│   │   └── ...
│   │
│   ├── fingerprint/                   # 指纹生成模块
│   │   ├── generator.go               # type Generator interface
│   │   ├── new_generator.go           # func NewGenerator() Generator
│   │   ├── generate.go                # func (g *generator) Generate()
│   │   ├── extract_frames.go          # func extractFrames()
│   │   ├── calculate_phash.go         # func calculatePHash()
│   │   ├── hamming_distance.go        # func HammingDistance()
│   │   ├── dct_transform.go           # func dctTransform()
│   │   ├── resize_image.go            # func resizeImage()
│   │   └── ...
│   │
│   ├── matcher/                       # 重复检测模块
│   │   ├── matcher.go                 # type Matcher interface
│   │   ├── new_matcher.go             # func NewMatcher() Matcher
│   │   ├── find_duplicates.go         # func (m *matcher) FindDuplicates()
│   │   ├── calculate_similarity.go    # func (m *matcher) CalculateSimilarity()
│   │   ├── cluster_groups.go          # func (m *matcher) ClusterGroups()
│   │   ├── compare_fingerprints.go    # func compareFingerprints()
│   │   └── ...
│   │
│   ├── recommender/                   # 推荐模块
│   │   ├── recommender.go             # type Recommender interface
│   │   ├── new_recommender.go         # func NewRecommender() Recommender
│   │   ├── recommend.go               # func (r *recommender) Recommend()
│   │   ├── calculate_quality_score.go # func calculateQualityScore()
│   │   ├── calculate_retain_score.go  # func calculateRetainScore()
│   │   ├── sort_by_priority.go        # func sortByPriority()
│   │   └── ...
│   │
│   ├── storage/                       # 数据持久化（GORM + GORM-Gen）
│   │   ├── db.go                      # 数据库初始化
│   │   ├── init_db.go                 # func InitDB()
│   │   ├── close_db.go                # func CloseDB()
│   │   ├── auto_migrate.go            # func autoMigrate()
│   │   ├── create_indexes.go          # func createIndexes()
│   │   │
│   │   ├── video_repository.go        # type VideoRepository interface
│   │   ├── new_video_repository.go    # func NewVideoRepository()
│   │   ├── video_repo_create.go       # func (r *videoRepository) Create()
│   │   ├── video_repo_get_by_id.go    # func (r *videoRepository) GetByID()
│   │   ├── video_repo_get_by_path.go  # func (r *videoRepository) GetByPath()
│   │   ├── video_repo_update.go       # func (r *videoRepository) Update()
│   │   ├── video_repo_delete.go       # func (r *videoRepository) Delete()
│   │   ├── video_repo_list.go         # func (r *videoRepository) List()
│   │   ├── video_repo_find_by_duration_range.go
│   │   ├── video_repo_find_duplicate_candidates.go
│   │   ├── video_repo_find_need_fingerprint.go
│   │   └── video_repo_count.go
│   │   │
│   │   ├── fingerprint_repository.go
│   │   ├── new_fingerprint_repository.go
│   │   ├── fingerprint_repo_create.go
│   │   ├── fingerprint_repo_batch_create.go
│   │   ├── fingerprint_repo_get_by_video_id.go
│   │   ├── fingerprint_repo_find_by_phash.go
│   │   └── fingerprint_repo_delete_by_video_id.go
│   │   │
│   │   ├── duplicate_group_repository.go
│   │   ├── new_duplicate_group_repository.go
│   │   ├── duplicate_group_repo_create.go
│   │   ├── duplicate_group_repo_get_by_id.go
│   │   ├── duplicate_group_repo_list_all.go
│   │   ├── duplicate_group_repo_list_with_items.go
│   │   ├── duplicate_group_repo_delete.go
│   │   └── duplicate_group_repo_delete_all.go
│   │   │
│   │   ├── duplicate_group_item_repository.go
│   │   ├── new_duplicate_group_item_repository.go
│   │   ├── duplicate_group_item_repo_create.go
│   │   ├── duplicate_group_item_repo_batch_create.go
│   │   ├── duplicate_group_item_repo_get_by_id.go
│   │   ├── duplicate_group_item_repo_find_by_group_id.go
│   │   ├── duplicate_group_item_repo_find_recommended.go
│   │   ├── duplicate_group_item_repo_update_retain_score.go
│   │   ├── duplicate_group_item_repo_update_recommended.go
│   │   ├── duplicate_group_item_repo_delete.go
│   │   └── duplicate_group_item_repo_get_total_space_saved.go
│   │
│   ├── service/                       # 业务逻辑层
│   │   ├── scan_service.go            # type ScanService interface
│   │   ├── new_scan_service.go        # func NewScanService()
│   │   ├── scan_service_scan_directory.go
│   │   ├── scan_service_cancel_scan.go
│   │   ├── scan_service_get_history.go
│   │   ├── scan_service_delete_videos.go
│   │   ├── scan_service_restore_videos.go
│   │   ├── scan_service_empty_trash.go
│   │   ├── scan_service_get_storage_stats.go
│   │   ├── scan_service_get_video_by_id.go
│   │   └── scan_service_get_thumbnail.go
│   │   │
│   │   ├── dedup_service.go           # type DedupService interface
│   │   ├── new_dedup_service.go       # func NewDedupService()
│   │   ├── dedup_service_generate_fingerprints.go
│   │   ├── dedup_service_find_duplicates.go
│   │   └── dedup_service_get_groups.go
│   │   │
│   │   ├── recommend_service.go       # type RecommendService interface
│   │   ├── new_recommend_service.go   # func NewRecommendService()
│   │   ├── recommend_service_generate.go
│   │   ├── recommend_service_get_recommended.go
│   │   └── recommend_service_get_total_space_saved.go
│   │   │
│   │   └── settings_service.go
│   │
│   ├── api/                           # Wails绑定API
│   │   ├── app.go                     # type App struct
│   │   ├── new_app.go                 # func NewApp()
│   │   ├── app_on_startup.go          # func (a *App) OnStartup()
│   │   ├── app_select_directory.go    # func (a *App) SelectDirectory()
│   │   ├── app_start_scan.go          # func (a *App) StartScan()
│   │   ├── app_cancel_scan.go         # func (a *App) CancelScan()
│   │   ├── app_get_scan_history.go    # func (a *App) GetScanHistory()
│   │   ├── app_find_duplicates.go     # func (a *App) FindDuplicates()
│   │   ├── app_get_duplicate_groups.go
│   │   ├── app_get_duplicate_group_detail.go
│   │   ├── app_generate_recommendations.go
│   │   ├── app_get_recommended_deletions.go
│   │   ├── app_delete_videos.go
│   │   ├── app_restore_videos.go
│   │   ├── app_empty_trash.go
│   │   ├── app_get_storage_stats.go
│   │   ├── app_get_total_space_saved.go
│   │   ├── app_get_settings.go
│   │   ├── app_save_settings.go
│   │   ├── app_get_video_thumbnail.go
│   │   └── app_open_video_in_folder.go
│   │
│   └── utils/                         # 工具函数
│       ├── format_file_size.go
│       ├── format_duration.go
│       ├── format_bitrate.go
│       ├── parse_video_codec.go
│       ├── parse_resolution.go
│       ├── calculate_video_hash.go
│       └── constants.go
│
├── wire/                              # Wire DI 配置
│   ├── wire.go                        # Wire构建入口
│   └── wire_gen.go                    # 自动生成（不手动修改）
│
├── tools/
│   └── gen/
│       └── main.go                    # GORM-Gen代码生成
│
├── frontend/                          # Wails前端（React + TypeScript）
│   └── ...
│
├── build/
├── go.mod
├── go.sum
└── wails.json
```

---

## 二、Wire 依赖注入架构

### 2.1 Wire 设计原则

```
┌─────────────────────────────────────────────────────────────────┐
│                     Wire DI 设计原则                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. 接口驱动：所有模块通过接口交互，不直接依赖实现                 │
│  2. 构造函数注入：依赖通过构造函数传入，不全局变量                  │
│  3. Provider集合：每个模块提供自己的Provider集合                   │
│  4. 单例/多例控制：通过wire.Bind控制生命周期                      │
│  5. 自动代码生成：wire.go → wire_gen.go（不手动修改）              │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 2.2 Wire Provider 集合（按模块）

```go
// internal/scanner/wire.go
// +build wireinject

package scanner

import "github.com/google/wire"

// ScannerProviderSet 扫描模块Provider集合
var ScannerProviderSet = wire.NewSet(
    NewScanner,           // new_scanner.go
    wire.Bind(new(Scanner), new(*scanner)),
)
```

```go
// internal/fingerprint/wire.go
// +build wireinject

package fingerprint

import "github.com/google/wire"

// FingerprintProviderSet 指纹模块Provider集合
var FingerprintProviderSet = wire.NewSet(
    NewGenerator,         // new_generator.go
    wire.Bind(new(Generator), new(*generator)),
)
```

```go
// internal/matcher/wire.go
// +build wireinject

package matcher

import "github.com/google/wire"

// MatcherProviderSet 匹配模块Provider集合
var MatcherProviderSet = wire.NewSet(
    NewMatcher,           // new_matcher.go
    wire.Bind(new(Matcher), new(*matcher)),
)
```

```go
// internal/recommender/wire.go
// +build wireinject

package recommender

import "github.com/google/wire"

// RecommenderProviderSet 推荐模块Provider集合
var RecommenderProviderSet = wire.NewSet(
    NewRecommender,       // new_recommender.go
    wire.Bind(new(Recommender), new(*recommender)),
)
```

```go
// internal/storage/wire.go
// +build wireinject

package storage

import "github.com/google/wire"

// StorageProviderSet 存储模块Provider集合
var StorageProviderSet = wire.NewSet(
    NewVideoRepository,           // new_video_repository.go
    NewFingerprintRepository,       // new_fingerprint_repository.go
    NewDuplicateGroupRepository,    // new_duplicate_group_repository.go
    NewDuplicateGroupItemRepository, // new_duplicate_group_item_repository.go

    wire.Bind(new(interfaces.VideoRepository), new(*videoRepository)),
    wire.Bind(new(interfaces.FingerprintRepository), new(*fingerprintRepository)),
    wire.Bind(new(interfaces.DuplicateGroupRepository), new(*duplicateGroupRepository)),
    wire.Bind(new(interfaces.DuplicateGroupItemRepository), new(*duplicateGroupItemRepository)),
)
```

```go
// internal/service/wire.go
// +build wireinject

package service

import "github.com/google/wire"

// ServiceProviderSet 服务模块Provider集合
var ServiceProviderSet = wire.NewSet(
    NewScanService,       // new_scan_service.go
    NewDedupService,      // new_dedup_service.go
    NewRecommendService,  // new_recommend_service.go
    NewSettingsService,   // new_settings_service.go

    wire.Bind(new(interfaces.ScanService), new(*scanService)),
    wire.Bind(new(interfaces.DedupService), new(*dedupService)),
    wire.Bind(new(interfaces.RecommendService), new(*recommendService)),
    wire.Bind(new(interfaces.SettingsService), new(*settingsService)),
)
```

```go
// internal/api/wire.go
// +build wireinject

package api

import "github.com/google/wire"

// APIProviderSet API模块Provider集合
var APIProviderSet = wire.NewSet(
    NewApp,               // new_app.go
)
```

### 2.3 根 Wire 构建入口

```go
// wire/wire.go
// +build wireinject

package wire

import (
    "github.com/google/wire"
    "video-deduper/internal/api"
    "video-deduper/internal/fingerprint"
    "video-deduper/internal/matcher"
    "video-deduper/internal/recommender"
    "video-deduper/internal/scanner"
    "video-deduper/internal/service"
    "video-deduper/internal/storage"
)

// InitializeApp 构建完整的App实例（Wire入口）
func InitializeApp() (*api.App, error) {
    wire.Build(
        // 数据库初始化
        storage.InitDB,

        // 各模块Provider集合
        scanner.ScannerProviderSet,
        fingerprint.FingerprintProviderSet,
        matcher.MatcherProviderSet,
        recommender.RecommenderProviderSet,
        storage.StorageProviderSet,
        service.ServiceProviderSet,
        api.APIProviderSet,
    )
    return nil, nil
}
```

### 2.4 Wire 生成的代码（wire_gen.go）

```go
// wire/wire_gen.go
// Code generated by Wire. DO NOT EDIT.

package wire

import (
    "video-deduper/internal/api"
    "video-deduper/internal/fingerprint"
    "video-deduper/internal/matcher"
    "video-deduper/internal/recommender"
    "video-deduper/internal/scanner"
    "video-deduper/internal/service"
    "video-deduper/internal/storage"
)

// InitializeApp 构建完整的App实例
func InitializeApp() (*api.App, error) {
    db, err := storage.InitDB()
    if err != nil {
        return nil, err
    }

    videoRepository := storage.NewVideoRepository(db)
    fingerprintRepository := storage.NewFingerprintRepository(db)
    duplicateGroupRepository := storage.NewDuplicateGroupRepository(db)
    duplicateGroupItemRepository := storage.NewDuplicateGroupItemRepository(db)

    scanService := service.NewScanService(videoRepository, fingerprintRepository)
    dedupService := service.NewDedupService(
        videoRepository,
        fingerprintRepository,
        duplicateGroupRepository,
        duplicateGroupItemRepository,
        fingerprint.NewGenerator(),
        matcher.NewMatcher(),
    )
    recommendService := service.NewRecommendService(
        duplicateGroupRepository,
        duplicateGroupItemRepository,
        videoRepository,
        recommender.NewRecommender(),
    )
    settingsService := service.NewSettingsService()

    app := api.NewApp(scanService, dedupService, recommendService, settingsService)
    return app, nil
}
```

### 2.5 main.go（仅做wire.Build调用）

```go
// cmd/deduper/main.go
package main

import (
    "embed"
    "log"

    "github.com/wailsapp/wails/v3/pkg/application"
    "video-deduper/internal/api"
    "video-deduper/internal/storage"
    appwire "video-deduper/wire"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
    // Wire DI构建App实例
    app, err := appwire.InitializeApp()
    if err != nil {
        log.Fatal("failed to initialize app: ", err)
    }

    // 初始化数据库（在Wire中已构建，这里确保连接）
    if err := storage.InitDB("video-deduper.db"); err != nil {
        log.Fatal(err)
    }
    defer storage.CloseDB()

    // 创建Wails应用
    wailsApp := application.New(application.Options{
        Name:        "VideoDeduper",
        Description: "智能视频去重工具",
        Assets:      application.AssetOptions{
            Handler: application.BundledAssetFileServer(assets),
        },
    })

    wailsApp.NewWebviewWindowWithOptions(application.WebviewWindowOptions{
        Title:     "Video Deduper",
        Width:     1280,
        Height:    800,
        MinWidth:  800,
        MinHeight: 600,
        Center:    true,
    })

    // 绑定API（Wire注入的App实例）
    wailsApp.Bind(app)

    if err := wailsApp.Run(); err != nil {
        log.Fatal(err)
    }
}
```

---

## 三、单文件协议示例

### 3.1 实体文件示例

```go
// internal/models/video.go
// 文件: video.go
// 职责: 定义Video实体

package models

import "time"

// Video 视频文件实体
type Video struct {
    ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
    FilePath  string    `gorm:"type:text;not null;uniqueIndex:idx_video_path" json:"file_path"`
    FileName  string    `gorm:"type:text;not null" json:"file_name"`
    FileSize  int64     `gorm:"not null" json:"file_size"`
    FileHash  string    `gorm:"type:text" json:"file_hash"`
    Duration  float64   `gorm:"index:idx_video_duration" json:"duration"`
    Width     int       `json:"width"`
    Height    int       `json:"height"`
    Bitrate   int64     `json:"bitrate"`
    Codec     string    `gorm:"type:text" json:"codec"`
    FPS       float64   `json:"fps"`
    CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 返回表名
func (Video) TableName() string {
    return "videos"
}
```

```go
// internal/models/video_fingerprint.go
// 文件: video_fingerprint.go
// 职责: 定义VideoFingerprint实体

package models

type VideoFingerprint struct {
    ID         int64   `gorm:"primaryKey;autoIncrement" json:"id"`
    VideoID    int64   `gorm:"not null;index:idx_fingerprint_video_id" json:"video_id"`
    FrameIndex int     `gorm:"not null" json:"frame_index"`
    Timestamp  float64 `gorm:"not null" json:"timestamp"`
    PHash      string  `gorm:"type:text;not null;index:idx_fingerprint_phash" json:"phash"`
}

func (VideoFingerprint) TableName() string {
    return "video_fingerprints"
}
```

### 3.2 接口文件示例

```go
// internal/interfaces/video_repository.go
// 文件: video_repository.go
// 职责: 定义VideoRepository接口

package interfaces

import (
    "context"
    "video-deduper/internal/models"
)

// VideoRepository 视频数据访问接口
type VideoRepository interface {
    Create(ctx context.Context, video *models.Video) error
    GetByID(ctx context.Context, id int64) (*models.Video, error)
    GetByPath(ctx context.Context, path string) (*models.Video, error)
    Update(ctx context.Context, video *models.Video) error
    Delete(ctx context.Context, id int64) error
    List(ctx context.Context, offset, limit int) ([]*models.Video, error)
    FindByDurationRange(ctx context.Context, min, max float64) ([]*models.Video, error)
    FindDuplicateCandidates(ctx context.Context, video *models.Video) ([]*models.Video, error)
    FindNeedFingerprint(ctx context.Context, limit int) ([]*models.Video, error)
    Count(ctx context.Context) (int64, error)
}
```

```go
// internal/interfaces/fingerprint_repository.go
// 文件: fingerprint_repository.go
// 职责: 定义FingerprintRepository接口

package interfaces

import (
    "context"
    "video-deduper/internal/models"
)

// FingerprintRepository 指纹数据访问接口
type FingerprintRepository interface {
    Create(ctx context.Context, fp *models.VideoFingerprint) error
    BatchCreate(ctx context.Context, fps []*models.VideoFingerprint) error
    GetByVideoID(ctx context.Context, videoID int64) ([]*models.VideoFingerprint, error)
    FindByPHash(ctx context.Context, phash string) ([]*models.VideoFingerprint, error)
    DeleteByVideoID(ctx context.Context, videoID int64) error
}
```

### 3.3 构造函数文件示例

```go
// internal/storage/new_video_repository.go
// 文件: new_video_repository.go
// 职责: VideoRepository构造函数

package storage

import (
    "gorm.io/gorm"
    "video-deduper/internal/interfaces"
)

// NewVideoRepository 创建视频仓储实例
func NewVideoRepository(db *gorm.DB) interfaces.VideoRepository {
    return &videoRepository{db: db}
}
```

```go
// internal/storage/video_repository.go
// 文件: video_repository.go
// 职责: VideoRepository实现结构体

package storage

import (
    "gorm.io/gorm"
    "video-deduper/internal/interfaces"
)

// videoRepository 视频仓储实现
type videoRepository struct {
    db *gorm.DB
}

// 确保实现接口
var _ interfaces.VideoRepository = (*videoRepository)(nil)
```

### 3.4 方法文件示例

```go
// internal/storage/video_repo_create.go
// 文件: video_repo_create.go
// 职责: VideoRepository.Create方法

package storage

import (
    "context"
    "video-deduper/internal/models"
)

// Create 创建视频记录
func (r *videoRepository) Create(ctx context.Context, video *models.Video) error {
    return r.db.WithContext(ctx).Create(video).Error
}
```

```go
// internal/storage/video_repo_get_by_id.go
// 文件: video_repo_get_by_id.go
// 职责: VideoRepository.GetByID方法

package storage

import (
    "context"
    "video-deduper/internal/models"
)

// GetByID 按ID获取视频
func (r *videoRepository) GetByID(ctx context.Context, id int64) (*models.Video, error) {
    var video models.Video
    if err := r.db.WithContext(ctx).First(&video, id).Error; err != nil {
        return nil, err
    }
    return &video, nil
}
```

```go
// internal/storage/video_repo_get_by_path.go
// 文件: video_repo_get_by_path.go
// 职责: VideoRepository.GetByPath方法

package storage

import (
    "context"
    "video-deduper/internal/models"
)

// GetByPath 按路径获取视频
func (r *videoRepository) GetByPath(ctx context.Context, path string) (*models.Video, error) {
    var video models.Video
    if err := r.db.WithContext(ctx).Where("file_path = ?", path).First(&video).Error; err != nil {
        return nil, err
    }
    return &video, nil
}
```

```go
// internal/storage/video_repo_find_duplicate_candidates.go
// 文件: video_repo_find_duplicate_candidates.go
// 职责: VideoRepository.FindDuplicateCandidates方法

package storage

import (
    "context"
    "video-deduper/internal/models"
)

// FindDuplicateCandidates 查找潜在重复候选视频（L1+L2筛选）
func (r *videoRepository) FindDuplicateCandidates(ctx context.Context, video *models.Video) ([]*models.Video, error) {
    sizeMin := int64(float64(video.FileSize) * 0.8)
    sizeMax := int64(float64(video.FileSize) * 1.2)
    durationMin := video.Duration * 0.9
    durationMax := video.Duration * 1.1

    var videos []*models.Video
    err := r.db.WithContext(ctx).
        Where("id != ? AND file_size BETWEEN ? AND ? AND duration BETWEEN ? AND ?",
            video.ID, sizeMin, sizeMax, durationMin, durationMax).
        Find(&videos).Error
    return videos, err
}
```

### 3.5 服务层文件示例

```go
// internal/service/scan_service.go
// 文件: scan_service.go
// 职责: 定义ScanService接口

package service

import (
    "context"
    "video-deduper/internal/models"
)

// ScanService 扫描服务接口
type ScanService interface {
    ScanDirectory(ctx context.Context, path string, recursive bool, progressChan chan<- ScanProgress) error
    CancelScan() error
    GetHistory(ctx context.Context) ([]models.ScanRecord, error)
    DeleteVideos(ctx context.Context, videoIDs []int64) (*models.DeleteResult, error)
    RestoreVideos(ctx context.Context, videoIDs []int64) error
    EmptyTrash(ctx context.Context) error
    GetStorageStats(ctx context.Context) (*models.StorageStats, error)
    GetVideoByID(ctx context.Context, id int64) (*models.Video, error)
    GetThumbnail(ctx context.Context, videoID int64, timestamp float64) (string, error)
}

// ScanProgress 扫描进度
type ScanProgress struct {
    Total     int    `json:"total"`
    Processed int    `json:"processed"`
    Current   string `json:"current"`
    Status    string `json:"status"`
    Error     string `json:"error,omitempty"`
}
```

```go
// internal/service/new_scan_service.go
// 文件: new_scan_service.go
// 职责: ScanService构造函数

package service

import (
    "video-deduper/internal/interfaces"
    "video-deduper/internal/scanner"
)

// NewScanService 创建扫描服务实例
func NewScanService(
    videoRepo interfaces.VideoRepository,
    fingerprintRepo interfaces.FingerprintRepository,
    scanner scanner.Scanner,
) ScanService {
    return &scanService{
        videoRepo:       videoRepo,
        fingerprintRepo: fingerprintRepo,
        scanner:         scanner,
    }
}
```

```go
// internal/service/scan_service_scan_directory.go
// 文件: scan_service_scan_directory.go
// 职责: ScanService.ScanDirectory方法

package service

import (
    "context"
    "path/filepath"
    "video-deduper/internal/models"
)

// ScanDirectory 扫描指定目录
func (s *scanService) ScanDirectory(ctx context.Context, path string, recursive bool, progressChan chan<- ScanProgress) error {
    // 1. 发现视频文件
    videoFiles, err := s.scanner.ScanDirectory(ctx, path, recursive)
    if err != nil {
        return err
    }

    total := len(videoFiles)
    processed := 0

    for _, file := range videoFiles {
        // 检查是否已存在
        existing, _ := s.videoRepo.GetByPath(ctx, file.Path)
        if existing != nil {
            if existing.FileSize == file.Size {
                processed++
                continue
            }
        }

        // 提取元数据
        meta, err := s.scanner.ExtractMetadata(file.Path)
        if err != nil {
            progressChan <- ScanProgress{
                Total: total, Processed: processed,
                Current: file.Path, Status: "error", Error: err.Error(),
            }
            continue
        }

        // 创建或更新视频记录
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
            s.videoRepo.Update(ctx, video)
            s.fingerprintRepo.DeleteByVideoID(ctx, video.ID)
        } else {
            s.videoRepo.Create(ctx, video)
        }

        processed++
        progressChan <- ScanProgress{
            Total: total, Processed: processed,
            Current: file.Path, Status: "metadata_done",
        }
    }

    return nil
}
```

### 3.6 API层文件示例

```go
// internal/api/app.go
// 文件: app.go
// 职责: App结构体定义

package api

import (
    "context"
    "video-deduper/internal/service"
)

// App Wails应用结构体
type App struct {
    ctx              context.Context
    scanService      service.ScanService
    dedupService     service.DedupService
    recommendService service.RecommendService
    settingsService  service.SettingsService
}
```

```go
// internal/api/new_app.go
// 文件: new_app.go
// 职责: App构造函数

package api

import (
    "video-deduper/internal/service"
)

// NewApp 创建App实例
func NewApp(
    scanService service.ScanService,
    dedupService service.DedupService,
    recommendService service.RecommendService,
    settingsService service.SettingsService,
) *App {
    return &App{
        scanService:      scanService,
        dedupService:     dedupService,
        recommendService: recommendService,
        settingsService:  settingsService,
    }
}
```

```go
// internal/api/app_on_startup.go
// 文件: app_on_startup.go
// 职责: App.OnStartup方法

package api

import "context"

// OnStartup Wails启动时调用
func (a *App) OnStartup(ctx context.Context) {
    a.ctx = ctx
}
```

```go
// internal/api/app_select_directory.go
// 文件: app_select_directory.go
// 职责: App.SelectDirectory方法

package api

import (
    "github.com/wailsapp/wails/v3/pkg/application"
)

// SelectDirectory 打开目录选择对话框
func (a *App) SelectDirectory() (string, error) {
    return application.OpenDirectoryDialog(a.ctx, application.OpenDialogOptions{
        Title: "选择视频目录",
    })
}
```

```go
// internal/api/app_start_scan.go
// 文件: app_start_scan.go
// 职责: App.StartScan方法

package api

import (
    "github.com/wailsapp/wails/v3/pkg/application"
    "video-deduper/internal/service"
)

// StartScan 开始扫描目录
func (a *App) StartScan(path string, recursive bool) error {
    go func() {
        progressChan := make(chan service.ScanProgress, 100)

        err := a.scanService.ScanDirectory(a.ctx, path, recursive, progressChan)
        if err != nil {
            application.EventsEmit(a.ctx, "scan:error", err.Error())
            return
        }

        for progress := range progressChan {
            application.EventsEmit(a.ctx, "scan:progress", progress)
        }

        application.EventsEmit(a.ctx, "scan:complete", nil)
    }()

    return nil
}
```

---

## 四、完整文件清单

### 4.1 实体层（models/）

| 文件 | 职责 |
|------|------|
| video.go | Video实体定义 |
| video_fingerprint.go | VideoFingerprint实体定义 |
| duplicate_group.go | DuplicateGroup实体定义 |
| duplicate_group_item.go | DuplicateGroupItem实体定义 |
| scan_record.go | ScanRecord实体定义 |
| settings.go | Settings实体定义 |
| storage_stats.go | StorageStats实体定义 |
| delete_result.go | DeleteResult实体定义 |
| paginated_result.go | PaginatedResult泛型实体 |
| video_dto.go | VideoDTO数据传输对象 |
| duplicate_group_dto.go | DuplicateGroupDTO数据传输对象 |
| delete_recommendation_dto.go | DeleteRecommendationDTO数据传输对象 |

### 4.2 接口层（interfaces/）

| 文件 | 职责 |
|------|------|
| scanner.go | Scanner接口 |
| fingerprint_generator.go | FingerprintGenerator接口 |
| matcher.go | Matcher接口 |
| recommender.go | Recommender接口 |
| video_repository.go | VideoRepository接口 |
| fingerprint_repository.go | FingerprintRepository接口 |
| duplicate_group_repository.go | DuplicateGroupRepository接口 |
| duplicate_group_item_repository.go | DuplicateGroupItemRepository接口 |
| scan_service.go | ScanService接口 |
| dedup_service.go | DedupService接口 |
| recommend_service.go | RecommendService接口 |
| settings_service.go | SettingsService接口 |

### 4.3 存储层（storage/）

| 文件 | 职责 |
|------|------|
| db.go | DB全局变量 |
| init_db.go | InitDB函数 |
| close_db.go | CloseDB函数 |
| auto_migrate.go | autoMigrate函数 |
| create_indexes.go | createIndexes函数 |
| video_repository.go | videoRepository结构体 |
| new_video_repository.go | NewVideoRepository构造函数 |
| video_repo_create.go | Create方法 |
| video_repo_get_by_id.go | GetByID方法 |
| video_repo_get_by_path.go | GetByPath方法 |
| video_repo_update.go | Update方法 |
| video_repo_delete.go | Delete方法 |
| video_repo_list.go | List方法 |
| video_repo_find_by_duration_range.go | FindByDurationRange方法 |
| video_repo_find_duplicate_candidates.go | FindDuplicateCandidates方法 |
| video_repo_find_need_fingerprint.go | FindNeedFingerprint方法 |
| video_repo_count.go | Count方法 |
| fingerprint_repository.go | fingerprintRepository结构体 |
| new_fingerprint_repository.go | NewFingerprintRepository构造函数 |
| fingerprint_repo_create.go | Create方法 |
| fingerprint_repo_batch_create.go | BatchCreate方法 |
| fingerprint_repo_get_by_video_id.go | GetByVideoID方法 |
| fingerprint_repo_find_by_phash.go | FindByPHash方法 |
| fingerprint_repo_delete_by_video_id.go | DeleteByVideoID方法 |
| duplicate_group_repository.go | duplicateGroupRepository结构体 |
| new_duplicate_group_repository.go | NewDuplicateGroupRepository构造函数 |
| duplicate_group_repo_create.go | Create方法 |
| duplicate_group_repo_get_by_id.go | GetByID方法 |
| duplicate_group_repo_list_all.go | ListAll方法 |
| duplicate_group_repo_list_with_items.go | ListWithItems方法 |
| duplicate_group_repo_delete.go | Delete方法 |
| duplicate_group_repo_delete_all.go | DeleteAll方法 |
| duplicate_group_item_repository.go | duplicateGroupItemRepository结构体 |
| new_duplicate_group_item_repository.go | NewDuplicateGroupItemRepository构造函数 |
| duplicate_group_item_repo_create.go | Create方法 |
| duplicate_group_item_repo_batch_create.go | BatchCreate方法 |
| duplicate_group_item_repo_get_by_id.go | GetByID方法 |
| duplicate_group_item_repo_find_by_group_id.go | FindByGroupID方法 |
| duplicate_group_item_repo_find_recommended.go | FindRecommended方法 |
| duplicate_group_item_repo_update_retain_score.go | UpdateRetainScore方法 |
| duplicate_group_item_repo_update_recommended.go | UpdateRecommended方法 |
| duplicate_group_item_repo_delete.go | Delete方法 |
| duplicate_group_item_repo_get_total_space_saved.go | GetTotalSpaceSaved方法 |

### 4.4 服务层（service/）

| 文件 | 职责 |
|------|------|
| scan_service.go | ScanService接口 + ScanProgress结构体 |
| new_scan_service.go | NewScanService构造函数 |
| scan_service_scan_directory.go | ScanDirectory方法 |
| scan_service_cancel_scan.go | CancelScan方法 |
| scan_service_get_history.go | GetHistory方法 |
| scan_service_delete_videos.go | DeleteVideos方法 |
| scan_service_restore_videos.go | RestoreVideos方法 |
| scan_service_empty_trash.go | EmptyTrash方法 |
| scan_service_get_storage_stats.go | GetStorageStats方法 |
| scan_service_get_video_by_id.go | GetVideoByID方法 |
| scan_service_get_thumbnail.go | GetThumbnail方法 |
| dedup_service.go | DedupService接口 |
| new_dedup_service.go | NewDedupService构造函数 |
| dedup_service_generate_fingerprints.go | GenerateFingerprints方法 |
| dedup_service_find_duplicates.go | FindDuplicates方法 |
| dedup_service_get_groups.go | GetGroups方法 |
| dedup_service_get_group_detail.go | GetGroupDetail方法 |
| recommend_service.go | RecommendService接口 |
| new_recommend_service.go | NewRecommendService构造函数 |
| recommend_service_generate.go | GenerateRecommendations方法 |
| recommend_service_get_recommended.go | GetRecommendedDeletions方法 |
| recommend_service_get_total_space_saved.go | GetTotalSpaceSaved方法 |
| settings_service.go | SettingsService接口 |
| new_settings_service.go | NewSettingsService构造函数 |
| settings_service_get.go | Get方法 |
| settings_service_save.go | Save方法 |

### 4.5 API层（api/）

| 文件 | 职责 |
|------|------|
| app.go | App结构体定义 |
| new_app.go | NewApp构造函数 |
| app_on_startup.go | OnStartup方法 |
| app_select_directory.go | SelectDirectory方法 |
| app_start_scan.go | StartScan方法 |
| app_cancel_scan.go | CancelScan方法 |
| app_get_scan_history.go | GetScanHistory方法 |
| app_find_duplicates.go | FindDuplicates方法 |
| app_get_duplicate_groups.go | GetDuplicateGroups方法 |
| app_get_duplicate_group_detail.go | GetDuplicateGroupDetail方法 |
| app_generate_recommendations.go | GenerateRecommendations方法 |
| app_get_recommended_deletions.go | GetRecommendedDeletions方法 |
| app_delete_videos.go | DeleteVideos方法 |
| app_restore_videos.go | RestoreVideos方法 |
| app_empty_trash.go | EmptyTrash方法 |
| app_get_storage_stats.go | GetStorageStats方法 |
| app_get_total_space_saved.go | GetTotalSpaceSaved方法 |
| app_get_settings.go | GetSettings方法 |
| app_save_settings.go | SaveSettings方法 |
| app_get_video_thumbnail.go | GetVideoThumbnail方法 |
| app_open_video_in_folder.go | OpenVideoInFolder方法 |

### 4.6 Wire层（wire/）

| 文件 | 职责 |
|------|------|
| wire.go | Wire构建入口 |
| wire_gen.go | 自动生成（不手动修改） |

### 4.7 工具层（tools/gen/）

| 文件 | 职责 |
|------|------|
| main.go | GORM-Gen代码生成入口 |

---

## 五、go.mod 依赖

```go
module video-deduper

go 1.22

require (
    // Wails v3
    github.com/wailsapp/wails/v3 v3.0.0-alpha

    // Wire DI
    github.com/google/wire v0.6.0

    // GORM + SQLite
    gorm.io/gorm v1.25.10
    gorm.io/driver/sqlite v1.5.5
    gorm.io/gen v0.3.25

    // 图像处理
    github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646
    golang.org/x/image v0.17.0

    // 其他
    github.com/mattn/go-sqlite3 v1.14.22
)
```

---

## 六、构建命令

```bash
# 1. 生成GORM-Gen代码
cd tools/gen && go run main.go

# 2. 生成Wire代码
cd wire && wire

# 3. 开发模式
wails3 dev

# 4. 构建
wails3 build -platform windows/amd64,darwin/amd64,darwin/arm64,linux/amd64
```

---

## 七、总结

本方案采用 **Wire 依赖注入** + **单文件协议**（一函数一文件、一实体一文件），配合 **GORM + GORM-Gen** 数据层和 **Wails v3 + React** 前端，实现跨平台视频去重工具。

**单文件协议优势**：
- 代码导航极快（文件名即函数名）
- 变更影响范围明确（修改一个文件只影响一个函数）
- 测试文件一一对应，覆盖率统计精确
- 代码审查粒度细（每个PR只改一个函数）
- 新人上手快（看文件名就知道功能）

**Wire DI优势**：
- 编译时依赖注入，零运行时反射开销
- 依赖关系可视化（wire.go 即架构图）
- 自动处理依赖顺序和生命周期
- 接口驱动，便于Mock测试
