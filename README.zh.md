[English](README.md) | [中文](README.zh.md)

# 智能视频去重工具（Video Deduper）

一款用于查找并清理重复视频的桌面工具。基于 Go + Wails v3 + React + TypeScript + SQLite 构建。

## 功能特性

- **目录扫描** — 递归扫描文件夹中的视频文件，并提取时长、分辨率、码率、编码、帧率等元数据。
- **感知哈希指纹** — 从视频帧提取 pHash 指纹，可识别不同分辨率/编码的近似重复视频。
- **重复分组** — 将重复视频按相似度聚类成组。
- **智能推荐** — 根据画质、文件大小、编码、分辨率等因素，推荐删除哪些副本，优先保留最佳版本。
- **软删除** — 将视频移动到本地 `.video-deduper-trash` 回收站，而非直接永久删除；支持还原或清空回收站。
- **SQLite 本地存储** — 扫描历史、指纹、分组、设置等全部保存在本地数据库中。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.22+ |
| 桌面壳 | Wails v3 (alpha.6) |
| 前端 | React 18 + TypeScript + Vite |
| 样式 | Tailwind CSS + Headless UI |
| 状态管理 | Zustand |
| 依赖注入 | Google Wire |
| ORM / 数据库 | GORM + SQLite |
| 代码生成 | GORM-Gen |

## 环境要求

- [Go](https://go.dev/dl/) 1.22+
- [Node.js](https://nodejs.org/) + npm
- [ffmpeg](https://ffmpeg.org/download.html) / ffprobe — 用于提取视频元数据、抽帧、生成缩略图

在 macOS 上可用 Homebrew 安装：

```bash
brew install ffmpeg
```

## 构建

```bash
# 完整生产构建（前端 + Go 二进制）
./build.sh

# 运行构建好的二进制文件
./run.sh
```

编译后的二进制文件位于 `bin/video-deduper`。

## 开发

首次克隆仓库后，先安装前端依赖并构建资源。Go 应用会嵌入 `frontend/dist`，下方的 Go 测试也需要准备好这个目录。

```bash
(cd frontend && npm ci && npm run build)
```

然后在两个终端分别启动前端开发服务器和桌面应用：

```bash
# 终端 1 — 前端开发服务器
./dev-frontend.sh
# 地址：http://localhost:34115

# 终端 2 — Go 后端（使用已嵌入的前端产物）
./dev-backend.sh
```

Vite 开发服务器可在浏览器中预览界面，此时 Wails Go 绑定不可用。要在桌面应用中验证前端改动，请运行 `(cd frontend && npm run build)`，再重启 `./dev-backend.sh`。

### 常用命令

```bash
# 运行全部 Go 测试
go test ./...

# 运行单个测试
go test -run TestName ./internal/matcher

# 重新生成 Wire 依赖注入代码
wire ./wire

# 重新生成 GORM-Gen 查询代码
go run ./tools/gen

# 前端类型检查
cd frontend && npm run lint
```

## 项目结构

```
videoKiller/
├── cmd/deduper/          # Go 应用入口
├── frontend/             # React + TypeScript 前端
├── internal/
│   ├── api/              # Wails 绑定层
│   ├── service/          # 业务逻辑编排
│   ├── storage/          # GORM 仓储 + SQLite
│   ├── scanner/          # 目录扫描 + 元数据提取
│   ├── fingerprint/      # 抽帧 + pHash 指纹生成
│   ├── matcher/          # 指纹比对 + 重复聚类
│   ├── recommender/      # 删除/保留推荐评分
│   ├── models/           # GORM 实体与 DTO
│   ├── interfaces/       # 所有服务/仓储接口
│   └── utils/            # 工具函数
├── wire/                 # Wire DI 配置
├── tools/gen/            # GORM-Gen 代码生成器
├── build.sh              # 完整生产构建
├── dev-backend.sh        # 仅运行后端
├── dev-frontend.sh       # 运行前端开发服务器
└── run.sh                # 运行生产二进制
```

本项目严格遵循**单文件协议**：每个 Go 文件只包含一个导出的函数、方法、结构体或接口，文件名使用小写蛇形命名。完整规范见 `video_deduper_tech_spec_v4.md`。

## 开源协议

MIT
