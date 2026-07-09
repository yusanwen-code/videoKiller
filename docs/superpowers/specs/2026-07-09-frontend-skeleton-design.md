# Video Deduper 前端骨架设计

> 日期：2026-07-09  
> 范围：Wails v3 + React + TypeScript 前端骨架  
> 状态：已确认，等待实施

---

## 1. 背景与目标

根据 `video_deduper_tech_spec_v4.md`，本项目后端采用 Go + Wire + GORM + Wails v3，前端需要一套与后端 API 对应的 React TypeScript 骨架。

目标：
- 提供清晰、可扩展的前端目录结构。
- 屏蔽 `window.go.app.App.*` 细节，提供类型安全的 API 调用层。
- 接入 Wails 事件（扫描进度等）并与 React 状态联动。
- 保持轻量，避免过度工程。

---

## 2. 设计决策

| 决策项 | 选择 | 原因 |
|--------|------|------|
| 状态管理 | Zustand + React Context | Zustand 管理全局状态简洁高效；Context 用于 API 依赖注入，方便测试 |
| 路由 | 不使用外部路由库 | 桌面应用无 URL 路由需求；Sidebar 切换主视图，详情用抽屉/弹窗 |
| UI 方案 | Tailwind CSS + Headless UI | 体量小、可控性高，适合桌面应用 |
| 图标 | Lucide React | 简洁、与 Tailwind 配合好 |
| 构建工具 | Vite | Wails v3 默认集成 |

---

## 3. 目录结构

```
frontend/
├── package.json
├── tsconfig.json
├── tsconfig.node.json
├── vite.config.ts
├── index.html
├── tailwind.config.js
├── postcss.config.js
├── .gitignore
├── README.md
└── src/
    ├── main.tsx                 # React 挂载入口
    ├── App.tsx                  # 布局 + Sidebar + 当前页面切换
    ├── index.css                # Tailwind 指令 + 全局样式
    ├── vite-env.d.ts
    ├── wails.d.ts               # window.go 类型声明
    ├── api/
    │   ├── app.ts               # 封装所有 Wails Go 绑定调用
    │   └── events.ts            # Wails 事件监听封装
    ├── types/
    │   ├── models.ts            # 后端模型 TS 类型
    │   └── api.ts               # API 请求/响应类型
    ├── store/
    │   ├── appStore.ts          # 全局应用状态（当前页面、toast）
    │   ├── scanStore.ts         # 扫描状态与进度
    │   └── duplicateStore.ts    # 重复组与推荐删除
    ├── context/
    │   └── ApiProvider.tsx      # API 实例注入 Context
    ├── hooks/
    │   ├── useScan.ts
    │   ├── useDuplicateGroups.ts
    │   └── useSettings.ts
    ├── components/
    │   ├── layout/
    │   │   ├── AppLayout.tsx
    │   │   ├── Sidebar.tsx
    │   │   └── Header.tsx
    │   ├── scan/
    │   │   ├── ScanPanel.tsx
    │   │   └── ScanProgress.tsx
    │   ├── duplicates/
    │   │   ├── DuplicateGroupList.tsx
    │   │   ├── DuplicateGroupDetail.tsx
    │   │   └── VideoCard.tsx
    │   ├── settings/
    │   │   └── SettingsForm.tsx
    │   └── common/
    │       ├── Button.tsx
    │       ├── Loading.tsx
    │       ├── EmptyState.tsx
    │       └── Drawer.tsx
    └── pages/
        ├── DashboardPage.tsx
        ├── ScanPage.tsx
        ├── DuplicatesPage.tsx
        └── SettingsPage.tsx
```

---

## 4. API 封装层

### 4.1 绑定方法封装 (`src/api/app.ts`)

将 Wails 暴露的 `window.go.app.App.*` 方法统一封装为类型安全的 Promise 函数：

- `selectDirectory()`
- `startScan(path, recursive)`
- `cancelScan()`
- `getScanHistory()`
- `findDuplicates()`
- `getDuplicateGroups()`
- `getDuplicateGroupDetail(id)`
- `generateRecommendations()`
- `getRecommendedDeletions()`
- `deleteVideos(ids)`
- `restoreVideos(ids)`
- `emptyTrash()`
- `getStorageStats()`
- `getTotalSpaceSaved()`
- `getSettings()`
- `saveSettings(settings)`
- `getVideoThumbnail(videoId, timestamp)`
- `openVideoInFolder(videoId)`

错误处理：统一捕获 Wails 调用异常，转换为标准 `AppError`。

### 4.2 事件监听封装 (`src/api/events.ts`)

使用 Wails `EventsOn` / `EventsOff`：

- `scan:progress` -> 更新 `scanStore`
- `scan:complete` -> 设置扫描完成状态，刷新历史
- `scan:error` -> 写入错误提示

事件监听在应用启动时注册，组件卸载时清理。

---

## 5. 状态管理

### 5.1 React Context (`src/context/ApiProvider.tsx`)

注入 `appApi` 实例，组件通过 `useApi()` 消费。便于：
- 统一 API 入口
- 单元测试时 Mock API

### 5.2 Zustand Stores

- **`appStore`**：当前页面、Sidebar 折叠、全局 toast/通知。
- **`scanStore`**：扫描中状态、进度对象、扫描历史。
- **`duplicateStore`**：重复组列表、当前选中组、推荐删除项、加载状态。

---

## 6. 核心页面与流程

### 6.1 DashboardPage
- 统计卡片：总视频数、重复组数、可释放空间、最近扫描时间。
- 快捷入口：前往扫描页、前往重复组页。

### 6.2 ScanPage
- 目录选择按钮。
- 开始/取消扫描按钮。
- 实时进度条与当前处理文件。
- 扫描历史列表。

### 6.3 DuplicatesPage
- 重复组卡片列表。
- 点击卡片打开右侧详情抽屉。
- 抽屉内展示组内视频、推荐删除项、保留建议。
- 批量删除/恢复/打开文件夹操作。

### 6.4 SettingsPage
- 相似度阈值。
- 推荐策略（画质优先、空间优先等）。
- 保存/重置配置。

---

## 7. 依赖清单

```json
{
  "dependencies": {
    "react": "^18.3.0",
    "react-dom": "^18.3.0",
    "zustand": "^4.5.0",
    "lucide-react": "^0.400.0",
    "@headlessui/react": "^2.0.0",
    "clsx": "^2.1.0",
    "tailwind-merge": "^2.3.0"
  },
  "devDependencies": {
    "@types/react": "^18.3.0",
    "@types/react-dom": "^18.3.0",
    "@vitejs/plugin-react": "^4.3.0",
    "typescript": "^5.4.0",
    "vite": "^5.3.0",
    "tailwindcss": "^3.4.0",
    "postcss": "^8.4.0",
    "autoprefixer": "^10.4.0"
  }
}
```

---

## 8. 风险与后续考虑

- Wails v3 仍处于 alpha，API 可能有变，需关注 `window.go` 绑定生成规则。
- 当前骨架不包含测试，后续应补充 `*.test.tsx` 和 API Mock。
- 若后续出现深链需求，可再评估引入 `wouter` 等轻量路由。

---

## 9. 审批记录

- 2026-07-09：与用户确认状态管理、路由、UI 方案后定稿。
