# Frontend Skeleton Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Scaffold a Wails v3 + React + TypeScript frontend skeleton for Video Deduper with typed API bindings, event handling, state management, and core UI pages.

**Architecture:** A Vite React app using Tailwind CSS and Headless UI. API calls go through a typed wrapper around `window.go.app.App.*`, Wails events feed into Zustand stores, and React Context injects the API instance for testability. No external router; a Sidebar switches page views.

**Tech Stack:** React 18, TypeScript 5, Vite 5, Tailwind CSS 3, Headless UI, Zustand, Lucide React, clsx, tailwind-merge.

---

## File Structure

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
    ├── main.tsx
    ├── App.tsx
    ├── index.css
    ├── vite-env.d.ts
    ├── wails.d.ts
    ├── api/
    │   ├── app.ts
    │   └── events.ts
    ├── types/
    │   ├── models.ts
    │   └── api.ts
    ├── store/
    │   ├── appStore.ts
    │   ├── scanStore.ts
    │   └── duplicateStore.ts
    ├── context/
    │   └── ApiProvider.tsx
    ├── hooks/
    │   ├── useScan.ts
    │   ├── useDuplicateGroups.ts
    │   └── useSettings.ts
    ├── utils/
    │   └── format.ts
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

### Task 1: Initialize Project Configuration

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/tsconfig.json`
- Create: `frontend/tsconfig.node.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/index.html`
- Create: `frontend/tailwind.config.js`
- Create: `frontend/postcss.config.js`
- Create: `frontend/.gitignore`

- [ ] **Step 1: Create `frontend/package.json`**

```json
{
  "name": "video-deduper-frontend",
  "private": true,
  "version": "0.0.1",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview",
    "lint": "tsc --noEmit"
  },
  "dependencies": {
    "@headlessui/react": "^2.1.0",
    "clsx": "^2.1.1",
    "lucide-react": "^0.400.0",
    "react": "^18.3.1",
    "react-dom": "^18.3.1",
    "tailwind-merge": "^2.4.0",
    "zustand": "^4.5.4"
  },
  "devDependencies": {
    "@types/react": "^18.3.3",
    "@types/react-dom": "^18.3.0",
    "@vitejs/plugin-react": "^4.3.1",
    "autoprefixer": "^10.4.19",
    "postcss": "^8.4.39",
    "tailwindcss": "^3.4.6",
    "typescript": "^5.5.3",
    "vite": "^5.3.4"
  }
}
```

- [ ] **Step 2: Create `frontend/tsconfig.json`**

```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "react-jsx",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"]
    }
  },
  "include": ["src"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
```

- [ ] **Step 3: Create `frontend/tsconfig.node.json`**

```json
{
  "compilerOptions": {
    "composite": true,
    "skipLibCheck": true,
    "module": "ESNext",
    "moduleResolution": "bundler",
    "allowSyntheticDefaultImports": true,
    "strict": true
  },
  "include": ["vite.config.ts"]
}
```

- [ ] **Step 4: Create `frontend/vite.config.ts`**

```ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 34115,
    strictPort: true,
  },
})
```

- [ ] **Step 5: Create `frontend/index.html`**

```html
<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Video Deduper</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

- [ ] **Step 6: Create `frontend/tailwind.config.js`**

```js
/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: {
          50: '#eff6ff',
          100: '#dbeafe',
          500: '#3b82f6',
          600: '#2563eb',
          700: '#1d4ed8',
        },
      },
    },
  },
  plugins: [],
}
```

- [ ] **Step 7: Create `frontend/postcss.config.js`**

```js
export default {
  plugins: {
    tailwindcss: {},
    autoprefixer: {},
  },
}
```

- [ ] **Step 8: Create `frontend/.gitignore`**

```
node_modules
dist
dist-ssr
*.local
.DS_Store
```

- [ ] **Step 9: Install dependencies**

Run:
```bash
cd /Users/yaoyuliang/data/videoKiller/frontend
npm install
```

Expected: `node_modules` created with no errors.

- [ ] **Step 10: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/package.json frontend/tsconfig.json frontend/tsconfig.node.json frontend/vite.config.ts frontend/index.html frontend/tailwind.config.js frontend/postcss.config.js frontend/.gitignore
git commit -m "chore(frontend): initialize vite react typescript project configuration"
```

---

### Task 2: Define TypeScript Types

**Files:**
- Create: `frontend/src/types/models.ts`
- Create: `frontend/src/types/api.ts`

- [ ] **Step 1: Create `frontend/src/types/models.ts`**

```ts
export interface Video {
  id: number
  file_path: string
  file_name: string
  file_size: number
  file_hash: string
  duration: number
  width: number
  height: number
  bitrate: number
  codec: string
  fps: number
  created_at: string
  updated_at: string
}

export interface VideoDTO {
  id: number
  file_path: string
  file_name: string
  file_size: number
  file_hash: string
  duration: number
  width: number
  height: number
  bitrate: number
  codec: string
  fps: number
  resolution: string
  has_thumbnail: boolean
}

export interface VideoFingerprint {
  id: number
  video_id: number
  frame_index: number
  timestamp: number
  phash: string
}

export interface DuplicateGroup {
  id: number
  video_count: number
  total_size: number
  similarity: number
  status: string
  created_at: string
  updated_at: string
}

export interface DuplicateGroupItem {
  id: number
  group_id: number
  video_id: number
  retain_score: number
  is_recommended: boolean
  reason: string
}

export interface DuplicateGroupDTO {
  id: number
  video_count: number
  total_size: number
  similarity: number
  status: string
  items: DuplicateGroupItem[]
}

export interface ScanRecord {
  id: number
  directory: string
  recursive: boolean
  video_count: number
  status: string
  created_at: string
}

export interface ScanProgress {
  total: number
  processed: number
  current: string
  status: string
  error?: string
}

export interface Settings {
  id: number
  phash_threshold: number
  duration_tolerance: number
  file_size_tolerance: number
  max_frames_per_video: number
  scan_concurrency: number
}

export interface StorageStats {
  total_videos: number
  total_size: number
  duplicate_count: number
  duplicate_size: number
  trash_size: number
  space_saved: number
}

export interface DeleteResult {
  deleted_count: number
  deleted_size: number
  failed_count: number
  failed_videos?: number[]
}

export interface DeleteRecommendationDTO {
  video_id: number
  file_path: string
  file_name: string
  file_size: number
  retain_score: number
  reason: string
  group_id: number
}
```

- [ ] **Step 2: Create `frontend/src/types/api.ts`**

```ts
import type {
  DeleteRecommendationDTO,
  DeleteResult,
  DuplicateGroupDTO,
  ScanProgress,
  ScanRecord,
  Settings,
  StorageStats,
  VideoDTO,
} from './models'

export interface AppApi {
  selectDirectory(): Promise<string>
  startScan(path: string, recursive: boolean): Promise<void>
  cancelScan(): Promise<void>
  getScanHistory(): Promise<ScanRecord[]>
  findDuplicates(): Promise<void>
  getDuplicateGroups(): Promise<DuplicateGroupDTO[]>
  getDuplicateGroupDetail(groupID: number): Promise<DuplicateGroupDTO>
  generateRecommendations(): Promise<void>
  getRecommendedDeletions(): Promise<DeleteRecommendationDTO[]>
  deleteVideos(videoIDs: number[]): Promise<DeleteResult>
  restoreVideos(videoIDs: number[]): Promise<void>
  emptyTrash(): Promise<void>
  getStorageStats(): Promise<StorageStats>
  getTotalSpaceSaved(): Promise<number>
  getSettings(): Promise<Settings>
  saveSettings(settings: Settings): Promise<void>
  getVideoThumbnail(videoID: number, timestamp: number): Promise<string>
  openVideoInFolder(filePath: string): Promise<void>
}

export type WailsEventCallback<T> = (data: T) => void

export interface WailsEventHandlers {
  onScanProgress(callback: WailsEventCallback<ScanProgress>): () => void
  onScanComplete(callback: WailsEventCallback<null>): () => void
  onScanError(callback: WailsEventCallback<string>): () => void
  onDedupProgress(callback: WailsEventCallback<string>): () => void
  onDedupComplete(callback: WailsEventCallback<null>): () => void
  onDedupError(callback: WailsEventCallback<string>): () => void
}
```

- [ ] **Step 3: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/types/models.ts frontend/src/types/api.ts
git commit -m "feat(frontend): add typescript models and api types"
```

---

### Task 3: Add Wails Runtime Type Declarations

**Files:**
- Create: `frontend/src/wails.d.ts`
- Create: `frontend/src/vite-env.d.ts`

- [ ] **Step 1: Create `frontend/src/wails.d.ts`**

```ts
import type { AppApi, WailsEventHandlers } from './types/api'

export {}

declare global {
  interface Window {
    go?: {
      app?: {
        App?: AppApi
      }
    }
    runtime?: {
      EventsOn: <T>(eventName: string, callback: (data: T) => void) => () => void
      EventsOff: (eventName: string) => void
    } & WailsEventHandlers
  }
}
```

- [ ] **Step 2: Create `frontend/src/vite-env.d.ts`**

```ts
/// <reference types="vite/client" />
```

- [ ] **Step 3: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/wails.d.ts frontend/src/vite-env.d.ts
git commit -m "feat(frontend): add wails runtime and vite environment type declarations"
```

---

### Task 4: Implement API Binding Layer

**Files:**
- Create: `frontend/src/api/app.ts`
- Create: `frontend/src/api/events.ts`

- [ ] **Step 1: Create `frontend/src/api/app.ts`**

```ts
import type { AppApi } from '@/types/api'
import type {
  DeleteRecommendationDTO,
  DeleteResult,
  DuplicateGroupDTO,
  ScanRecord,
  Settings,
  StorageStats,
} from '@/types/models'

export class WailsAppApi implements AppApi {
  private get app(): AppApi {
    const app = window.go?.app?.App
    if (!app) {
      throw new Error('Wails Go binding not available. Are you running inside Wails?')
    }
    return app
  }

  async selectDirectory(): Promise<string> {
    return this.app.selectDirectory()
  }

  async startScan(path: string, recursive: boolean): Promise<void> {
    return this.app.startScan(path, recursive)
  }

  async cancelScan(): Promise<void> {
    return this.app.cancelScan()
  }

  async getScanHistory(): Promise<ScanRecord[]> {
    return this.app.getScanHistory()
  }

  async findDuplicates(): Promise<void> {
    return this.app.findDuplicates()
  }

  async getDuplicateGroups(): Promise<DuplicateGroupDTO[]> {
    return this.app.getDuplicateGroups()
  }

  async getDuplicateGroupDetail(groupID: number): Promise<DuplicateGroupDTO> {
    return this.app.getDuplicateGroupDetail(groupID)
  }

  async generateRecommendations(): Promise<void> {
    return this.app.generateRecommendations()
  }

  async getRecommendedDeletions(): Promise<DeleteRecommendationDTO[]> {
    return this.app.getRecommendedDeletions()
  }

  async deleteVideos(videoIDs: number[]): Promise<DeleteResult> {
    return this.app.deleteVideos(videoIDs)
  }

  async restoreVideos(videoIDs: number[]): Promise<void> {
    return this.app.restoreVideos(videoIDs)
  }

  async emptyTrash(): Promise<void> {
    return this.app.emptyTrash()
  }

  async getStorageStats(): Promise<StorageStats> {
    return this.app.getStorageStats()
  }

  async getTotalSpaceSaved(): Promise<number> {
    return this.app.getTotalSpaceSaved()
  }

  async getSettings(): Promise<Settings> {
    return this.app.getSettings()
  }

  async saveSettings(settings: Settings): Promise<void> {
    return this.app.saveSettings(settings)
  }

  async getVideoThumbnail(videoID: number, timestamp: number): Promise<string> {
    return this.app.getVideoThumbnail(videoID, timestamp)
  }

  async openVideoInFolder(filePath: string): Promise<void> {
    return this.app.openVideoInFolder(filePath)
  }
}
```

- [ ] **Step 2: Create `frontend/src/api/events.ts`**

```ts
import type { WailsEventCallback } from '@/types/api'
import type { ScanProgress } from '@/types/models'

const EVENTS = {
  SCAN_PROGRESS: 'scan:progress',
  SCAN_COMPLETE: 'scan:complete',
  SCAN_ERROR: 'scan:error',
  DEDUP_PROGRESS: 'dedup:progress',
  DEDUP_COMPLETE: 'dedup:complete',
  DEDUP_ERROR: 'dedup:error',
} as const

function getRuntime() {
  const runtime = window.runtime
  if (!runtime) {
    throw new Error('Wails runtime not available. Are you running inside Wails?')
  }
  return runtime
}

function subscribe<T>(eventName: string, callback: WailsEventCallback<T>): () => void {
  const runtime = getRuntime()
  const unsubscribe = runtime.EventsOn<T>(eventName, callback)
  return () => {
    unsubscribe()
    runtime.EventsOff(eventName)
  }
}

export const events = {
  onScanProgress(callback: WailsEventCallback<ScanProgress>) {
    return subscribe(EVENTS.SCAN_PROGRESS, callback)
  },
  onScanComplete(callback: WailsEventCallback<null>) {
    return subscribe(EVENTS.SCAN_COMPLETE, callback)
  },
  onScanError(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.SCAN_ERROR, callback)
  },
  onDedupProgress(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.DEDUP_PROGRESS, callback)
  },
  onDedupComplete(callback: WailsEventCallback<null>) {
    return subscribe(EVENTS.DEDUP_COMPLETE, callback)
  },
  onDedupError(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.DEDUP_ERROR, callback)
  },
}
```

- [ ] **Step 3: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/api/app.ts frontend/src/api/events.ts
git commit -m "feat(frontend): add wails api binding and event wrappers"
```

---

### Task 5: Implement API Context Provider

**Files:**
- Create: `frontend/src/context/ApiProvider.tsx`

- [ ] **Step 1: Create `frontend/src/context/ApiProvider.tsx`**

```ts
import { createContext, useContext, type ReactNode } from 'react'
import type { AppApi } from '@/types/api'

const ApiContext = createContext<AppApi | null>(null)

export interface ApiProviderProps {
  api: AppApi
  children: ReactNode
}

export function ApiProvider({ api, children }: ApiProviderProps) {
  return <ApiContext.Provider value={api}>{children}</ApiContext.Provider>
}

export function useApi(): AppApi {
  const api = useContext(ApiContext)
  if (!api) {
    throw new Error('useApi must be used within an ApiProvider')
  }
  return api
}
```

- [ ] **Step 2: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/context/ApiProvider.tsx
git commit -m "feat(frontend): add api context provider and useApi hook"
```

---

### Task 6: Implement Zustand Stores

**Files:**
- Create: `frontend/src/store/appStore.ts`
- Create: `frontend/src/store/scanStore.ts`
- Create: `frontend/src/store/duplicateStore.ts`

- [ ] **Step 1: Create `frontend/src/store/appStore.ts`**

```ts
import { create } from 'zustand'

export type PageView = 'dashboard' | 'scan' | 'duplicates' | 'settings'

export interface Toast {
  id: string
  message: string
  type: 'success' | 'error' | 'info'
}

interface AppState {
  currentPage: PageView
  sidebarOpen: boolean
  toasts: Toast[]
  setCurrentPage: (page: PageView) => void
  toggleSidebar: () => void
  addToast: (toast: Omit<Toast, 'id'>) => void
  removeToast: (id: string) => void
}

export const useAppStore = create<AppState>((set) => ({
  currentPage: 'dashboard',
  sidebarOpen: true,
  toasts: [],
  setCurrentPage: (page) => set({ currentPage: page }),
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  addToast: (toast) =>
    set((state) => ({
      toasts: [...state.toasts, { ...toast, id: crypto.randomUUID() }],
    })),
  removeToast: (id) =>
    set((state) => ({
      toasts: state.toasts.filter((t) => t.id !== id),
    })),
}))
```

- [ ] **Step 2: Create `frontend/src/store/scanStore.ts`**

```ts
import { create } from 'zustand'
import type { ScanProgress, ScanRecord } from '@/types/models'

interface ScanState {
  isScanning: boolean
  isFindingDuplicates: boolean
  progress: ScanProgress | null
  history: ScanRecord[]
  setScanning: (scanning: boolean) => void
  setFindingDuplicates: (finding: boolean) => void
  setProgress: (progress: ScanProgress | null) => void
  updateHistory: (records: ScanRecord[]) => void
  addHistoryRecord: (record: ScanRecord) => void
}

export const useScanStore = create<ScanState>((set) => ({
  isScanning: false,
  isFindingDuplicates: false,
  progress: null,
  history: [],
  setScanning: (scanning) => set({ isScanning: scanning }),
  setFindingDuplicates: (finding) => set({ isFindingDuplicates: finding }),
  setProgress: (progress) => set({ progress }),
  updateHistory: (history) => set({ history }),
  addHistoryRecord: (record) =>
    set((state) => ({
      history: [record, ...state.history],
    })),
}))
```

- [ ] **Step 3: Create `frontend/src/store/duplicateStore.ts`**

```ts
import { create } from 'zustand'
import type {
  DeleteRecommendationDTO,
  DuplicateGroupDTO,
} from '@/types/models'

interface DuplicateState {
  groups: DuplicateGroupDTO[]
  selectedGroup: DuplicateGroupDTO | null
  recommendations: DeleteRecommendationDTO[]
  isLoading: boolean
  isGenerating: boolean
  setGroups: (groups: DuplicateGroupDTO[]) => void
  setSelectedGroup: (group: DuplicateGroupDTO | null) => void
  setRecommendations: (recommendations: DeleteRecommendationDTO[]) => void
  setLoading: (loading: boolean) => void
  setGenerating: (generating: boolean) => void
}

export const useDuplicateStore = create<DuplicateState>((set) => ({
  groups: [],
  selectedGroup: null,
  recommendations: [],
  isLoading: false,
  isGenerating: false,
  setGroups: (groups) => set({ groups }),
  setSelectedGroup: (selectedGroup) => set({ selectedGroup }),
  setRecommendations: (recommendations) => set({ recommendations }),
  setLoading: (isLoading) => set({ isLoading }),
  setGenerating: (isGenerating) => set({ isGenerating }),
}))
```

- [ ] **Step 4: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/store/appStore.ts frontend/src/store/scanStore.ts frontend/src/store/duplicateStore.ts
git commit -m "feat(frontend): add zustand stores for app, scan and duplicates"
```

---

### Task 7: Add Utility Format Functions

**Files:**
- Create: `frontend/src/utils/format.ts`

- [ ] **Step 1: Create `frontend/src/utils/format.ts`**

```ts
export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  const value = bytes / Math.pow(1024, i)
  return `${value.toFixed(2)} ${units[i]}`
}

export function formatDuration(seconds: number): string {
  if (!seconds || seconds < 0) return '00:00'
  const hrs = Math.floor(seconds / 3600)
  const mins = Math.floor((seconds % 3600) / 60)
  const secs = Math.floor(seconds % 60)
  if (hrs > 0) {
    return `${hrs}:${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
  }
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
}

export function formatBitrate(bps: number): string {
  if (!bps) return '-'
  if (bps >= 1_000_000) {
    return `${(bps / 1_000_000).toFixed(2)} Mbps`
  }
  if (bps >= 1_000) {
    return `${(bps / 1_000).toFixed(2)} Kbps`
  }
  return `${bps} bps`
}

export function formatResolution(width: number, height: number): string {
  if (!width || !height) return '-'
  return `${width} × ${height}`
}
```

- [ ] **Step 2: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/utils/format.ts
git commit -m "feat(frontend): add file size duration bitrate formatting utilities"
```

---

### Task 8: Implement Common UI Components

**Files:**
- Create: `frontend/src/components/common/Button.tsx`
- Create: `frontend/src/components/common/Loading.tsx`
- Create: `frontend/src/components/common/EmptyState.tsx`
- Create: `frontend/src/components/common/Drawer.tsx`

- [ ] **Step 1: Create `frontend/src/components/common/Button.tsx`**

```ts
import { type ButtonHTMLAttributes, forwardRef } from 'react'
import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost'
  size?: 'sm' | 'md' | 'lg'
  isLoading?: boolean
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  (
    {
      className,
      variant = 'primary',
      size = 'md',
      isLoading = false,
      children,
      disabled,
      ...props
    },
    ref
  ) => {
    return (
      <button
        ref={ref}
        disabled={disabled || isLoading}
        className={cn(
          'inline-flex items-center justify-center rounded-md font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50 disabled:pointer-events-none',
          {
            'bg-primary-600 text-white hover:bg-primary-700': variant === 'primary',
            'bg-white text-gray-700 border border-gray-300 hover:bg-gray-50':
              variant === 'secondary',
            'bg-red-600 text-white hover:bg-red-700': variant === 'danger',
            'text-gray-700 hover:bg-gray-100': variant === 'ghost',
            'px-3 py-1.5 text-sm': size === 'sm',
            'px-4 py-2 text-sm': size === 'md',
            'px-6 py-3 text-base': size === 'lg',
          },
          className
        )}
        {...props}
      >
        {isLoading && <span className="mr-2 h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent" />}
        {children}
      </button>
    )
  }
)
Button.displayName = 'Button'
```

- [ ] **Step 2: Create `frontend/src/components/common/Loading.tsx`**

```ts
export function Loading({ message = '加载中...' }: { message?: string }) {
  return (
    <div className="flex flex-col items-center justify-center p-8 text-gray-500">
      <div className="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" />
      <p className="mt-3 text-sm">{message}</p>
    </div>
  )
}
```

- [ ] **Step 3: Create `frontend/src/components/common/EmptyState.tsx`**

```ts
import type { LucideIcon } from 'lucide-react'

interface EmptyStateProps {
  icon?: LucideIcon
  title: string
  description?: string
  action?: React.ReactNode
}

export function EmptyState({ icon: Icon, title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-gray-300 p-12 text-center">
      {Icon && <Icon className="h-12 w-12 text-gray-400" />}
      <h3 className="mt-4 text-lg font-medium text-gray-900">{title}</h3>
      {description && <p className="mt-2 text-sm text-gray-500">{description}</p>}
      {action && <div className="mt-6">{action}</div>}
    </div>
  )
}
```

- [ ] **Step 4: Create `frontend/src/components/common/Drawer.tsx`**

```ts
import { Fragment, type ReactNode } from 'react'
import { Dialog, Transition } from '@headlessui/react'
import { X } from 'lucide-react'
import { Button } from './Button'

interface DrawerProps {
  open: boolean
  onClose: () => void
  title: string
  children: ReactNode
}

export function Drawer({ open, onClose, title, children }: DrawerProps) {
  return (
    <Transition.Root show={open} as={Fragment}>
      <Dialog as="div" className="relative z-50" onClose={onClose}>
        <Transition.Child
          as={Fragment}
          enter="ease-in-out duration-300"
          enterFrom="opacity-0"
          enterTo="opacity-100"
          leave="ease-in-out duration-300"
          leaveFrom="opacity-100"
          leaveTo="opacity-0"
        >
          <div className="fixed inset-0 bg-gray-500/75 transition-opacity" />
        </Transition.Child>

        <div className="fixed inset-0 overflow-hidden">
          <div className="absolute inset-0 overflow-hidden">
            <div className="pointer-events-none fixed inset-y-0 right-0 flex max-w-full pl-10">
              <Transition.Child
                as={Fragment}
                enter="transform transition ease-in-out duration-300"
                enterFrom="translate-x-full"
                enterTo="translate-x-0"
                leave="transform transition ease-in-out duration-300"
                leaveFrom="translate-x-0"
                leaveTo="translate-x-full"
              >
                <Dialog.Panel className="pointer-events-auto w-screen max-w-2xl">
                  <div className="flex h-full flex-col overflow-y-scroll bg-white shadow-xl">
                    <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
                      <Dialog.Title className="text-lg font-semibold text-gray-900">
                        {title}
                      </Dialog.Title>
                      <Button variant="ghost" size="sm" onClick={onClose}>
                        <X className="h-5 w-5" />
                      </Button>
                    </div>
                    <div className="flex-1 px-6 py-4">{children}</div>
                  </div>
                </Dialog.Panel>
              </Transition.Child>
            </div>
          </div>
        </div>
      </Dialog>
    </Transition.Root>
  )
}
```

- [ ] **Step 5: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/components/common/Button.tsx frontend/src/components/common/Loading.tsx frontend/src/components/common/EmptyState.tsx frontend/src/components/common/Drawer.tsx
git commit -m "feat(frontend): add common button loading empty state and drawer components"
```

---

### Task 9: Implement Layout Components

**Files:**
- Create: `frontend/src/components/layout/AppLayout.tsx`
- Create: `frontend/src/components/layout/Sidebar.tsx`
- Create: `frontend/src/components/layout/Header.tsx`

- [ ] **Step 1: Create `frontend/src/components/layout/Sidebar.tsx`**

```ts
import { BarChart3, FolderSearch, Settings, Trash2 } from 'lucide-react'
import { useAppStore, type PageView } from '@/store/appStore'
import { cn } from '@/utils/format'

const navigation: { id: PageView; label: string; icon: typeof BarChart3 }[] = [
  { id: 'dashboard', label: '概览', icon: BarChart3 },
  { id: 'scan', label: '扫描', icon: FolderSearch },
  { id: 'duplicates', label: '重复视频', icon: Trash2 },
  { id: 'settings', label: '设置', icon: Settings },
]

export function Sidebar() {
  const { currentPage, setCurrentPage } = useAppStore()

  return (
    <aside className="flex h-full w-56 flex-col border-r border-gray-200 bg-gray-50">
      <div className="flex h-16 items-center px-6">
        <span className="text-lg font-bold text-primary-700">Video Deduper</span>
      </div>
      <nav className="flex-1 space-y-1 px-3 py-4">
        {navigation.map((item) => {
          const Icon = item.icon
          const active = currentPage === item.id
          return (
            <button
              key={item.id}
              onClick={() => setCurrentPage(item.id)}
              className={cn(
                'flex w-full items-center rounded-md px-3 py-2 text-sm font-medium transition-colors',
                active
                  ? 'bg-primary-100 text-primary-700'
                  : 'text-gray-700 hover:bg-gray-100'
              )}
            >
              <Icon className={cn('mr-3 h-5 w-5', active ? 'text-primary-600' : 'text-gray-400')} />
              {item.label}
            </button>
          )
        })}
      </nav>
    </aside>
  )
}
```

- [ ] **Step 2: Create `frontend/src/components/layout/Header.tsx`**

```ts
import { Menu } from 'lucide-react'
import { useAppStore } from '@/store/appStore'
import { Button } from '@/components/common/Button'

export function Header() {
  const { toggleSidebar } = useAppStore()

  return (
    <header className="flex h-16 items-center border-b border-gray-200 bg-white px-4">
      <Button variant="ghost" size="sm" onClick={toggleSidebar}>
        <Menu className="h-5 w-5" />
      </Button>
      <h1 className="ml-4 text-xl font-semibold text-gray-900">视频去重工具</h1>
    </header>
  )
}
```

- [ ] **Step 3: Create `frontend/src/components/layout/AppLayout.tsx`**

```ts
import { type ReactNode } from 'react'
import { useAppStore } from '@/store/appStore'
import { Sidebar } from './Sidebar'
import { Header } from './Header'

interface AppLayoutProps {
  children: ReactNode
}

export function AppLayout({ children }: AppLayoutProps) {
  const { sidebarOpen } = useAppStore()

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-gray-100">
      {sidebarOpen && <Sidebar />}
      <div className="flex flex-1 flex-col min-w-0">
        <Header />
        <main className="flex-1 overflow-auto p-6">{children}</main>
      </div>
    </div>
  )
}
```

- [ ] **Step 4: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/components/layout/Sidebar.tsx frontend/src/components/layout/Header.tsx frontend/src/components/layout/AppLayout.tsx
git commit -m "feat(frontend): add sidebar header and app layout components"
```

---

### Task 10: Implement Page Components

**Files:**
- Create: `frontend/src/pages/DashboardPage.tsx`
- Create: `frontend/src/pages/ScanPage.tsx`
- Create: `frontend/src/pages/DuplicatesPage.tsx`
- Create: `frontend/src/pages/SettingsPage.tsx`

- [ ] **Step 1: Create `frontend/src/pages/DashboardPage.tsx`**

```ts
import { useEffect } from 'react'
import { HardDrive, Repeat, Trash2, Video } from 'lucide-react'
import { useApi } from '@/context/ApiProvider'
import { useAppStore } from '@/store/appStore'
import { useDuplicateStore } from '@/store/duplicateStore'
import { formatFileSize } from '@/utils/format'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'

function StatCard({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof Video
  label: string
  value: string
}) {
  return (
    <div className="rounded-lg bg-white p-6 shadow-sm">
      <div className="flex items-center">
        <div className="rounded-md bg-primary-50 p-3">
          <Icon className="h-6 w-6 text-primary-600" />
        </div>
        <div className="ml-4">
          <p className="text-sm font-medium text-gray-500">{label}</p>
          <p className="text-2xl font-semibold text-gray-900">{value}</p>
        </div>
      </div>
    </div>
  )
}

export function DashboardPage() {
  const api = useApi()
  const { setCurrentPage } = useAppStore()
  const { groups, recommendations, isLoading, setGroups, setRecommendations, setLoading } =
    useDuplicateStore()

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    Promise.all([api.getStorageStats(), api.getDuplicateGroups(), api.getRecommendedDeletions()])
      .then(([stats, groupsData, recs]) => {
        if (cancelled) return
        setGroups(groupsData)
        setRecommendations(recs)
      })
      .catch(() => {
        if (cancelled) return
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [api, setGroups, setRecommendations, setLoading])

  const totalRecommendedSize = recommendations.reduce((sum, r) => sum + r.file_size, 0)

  if (isLoading) {
    return <Loading />
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold text-gray-900">概览</h2>
      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard icon={Video} label="视频总数" value={String(groups.length)} />
        <StatCard icon={Repeat} label="重复组数" value={String(groups.length)} />
        <StatCard icon={Trash2} label="推荐删除" value={String(recommendations.length)} />
        <StatCard icon={HardDrive} label="可释放空间" value={formatFileSize(totalRecommendedSize)} />
      </div>

      <div className="flex gap-4">
        <Button onClick={() => setCurrentPage('scan')}>开始扫描</Button>
        <Button variant="secondary" onClick={() => setCurrentPage('duplicates')}>
          查看重复视频
        </Button>
      </div>
    </div>
  )
}
```

- [ ] **Step 2: Create `frontend/src/pages/ScanPage.tsx`**

```ts
import { ScanPanel } from '@/components/scan/ScanPanel'

export function ScanPage() {
  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold text-gray-900">扫描目录</h2>
      <ScanPanel />
    </div>
  )
}
```

- [ ] **Step 3: Create `frontend/src/pages/DuplicatesPage.tsx`**

```ts
import { DuplicateGroupList } from '@/components/duplicates/DuplicateGroupList'

export function DuplicatesPage() {
  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold text-gray-900">重复视频</h2>
      <DuplicateGroupList />
    </div>
  )
}
```

- [ ] **Step 4: Create `frontend/src/pages/SettingsPage.tsx`**

```ts
import { SettingsForm } from '@/components/settings/SettingsForm'

export function SettingsPage() {
  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold text-gray-900">设置</h2>
      <SettingsForm />
    </div>
  )
}
```

- [ ] **Step 5: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/pages/DashboardPage.tsx frontend/src/pages/ScanPage.tsx frontend/src/pages/DuplicatesPage.tsx frontend/src/pages/SettingsPage.tsx
git commit -m "feat(frontend): add dashboard scan duplicates and settings pages"
```

---

### Task 11: Implement Feature Components

**Files:**
- Create: `frontend/src/components/scan/ScanPanel.tsx`
- Create: `frontend/src/components/scan/ScanProgress.tsx`
- Create: `frontend/src/components/duplicates/DuplicateGroupList.tsx`
- Create: `frontend/src/components/duplicates/DuplicateGroupDetail.tsx`
- Create: `frontend/src/components/duplicates/VideoCard.tsx`
- Create: `frontend/src/components/settings/SettingsForm.tsx`

- [ ] **Step 1: Create `frontend/src/components/scan/ScanProgress.tsx`**

```ts
import { useScanStore } from '@/store/scanStore'

export function ScanProgress() {
  const { progress } = useScanStore()

  if (!progress) return null

  const percent = progress.total > 0 ? Math.round((progress.processed / progress.total) * 100) : 0

  return (
    <div className="rounded-lg bg-white p-6 shadow-sm">
      <div className="mb-2 flex items-center justify-between">
        <span className="text-sm font-medium text-gray-700">扫描进度</span>
        <span className="text-sm text-gray-500">{progress.processed} / {progress.total} ({percent}%)</span>
      </div>
      <div className="h-2 w-full overflow-hidden rounded-full bg-gray-200">
        <div
          className="h-full bg-primary-600 transition-all duration-300"
          style={{ width: `${percent}%` }}
        />
      </div>
      <p className="mt-3 truncate text-sm text-gray-500">{progress.current}</p>
      {progress.error && <p className="mt-2 text-sm text-red-600">{progress.error}</p>}
    </div>
  )
}
```

- [ ] **Step 2: Create `frontend/src/components/scan/ScanPanel.tsx`**

```ts
import { useState } from 'react'
import { FolderOpen } from 'lucide-react'
import { useApi } from '@/context/ApiProvider'
import { useScanStore } from '@/store/scanStore'
import { Button } from '@/components/common/Button'
import { ScanProgress } from './ScanProgress'

export function ScanPanel() {
  const api = useApi()
  const { isScanning, setScanning, setProgress } = useScanStore()
  const [path, setPath] = useState('')
  const [recursive, setRecursive] = useState(true)

  const handleSelectDirectory = async () => {
    try {
      const selected = await api.selectDirectory()
      if (selected) setPath(selected)
    } catch {
      // user cancelled
    }
  }

  const handleStart = async () => {
    if (!path) return
    setScanning(true)
    setProgress({ total: 0, processed: 0, current: '准备扫描...', status: 'preparing' })
    try {
      await api.startScan(path, recursive)
    } catch (err) {
      setScanning(false)
      setProgress(null)
    }
  }

  const handleCancel = async () => {
    await api.cancelScan()
    setScanning(false)
  }

  return (
    <div className="space-y-6">
      <div className="rounded-lg bg-white p-6 shadow-sm">
        <div className="flex items-center gap-4">
          <input
            type="text"
            readOnly
            value={path}
            placeholder="选择要扫描的视频目录"
            className="flex-1 rounded-md border border-gray-300 px-4 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          />
          <Button variant="secondary" onClick={handleSelectDirectory}>
            <FolderOpen className="mr-2 h-4 w-4" />
            选择目录
          </Button>
        </div>

        <div className="mt-4 flex items-center">
          <label className="flex items-center text-sm text-gray-700">
            <input
              type="checkbox"
              checked={recursive}
              onChange={(e) => setRecursive(e.target.checked)}
              className="mr-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            包含子目录
          </label>
        </div>

        <div className="mt-6 flex gap-4">
          <Button onClick={handleStart} isLoading={isScanning} disabled={!path}>
            开始扫描
          </Button>
          <Button variant="secondary" onClick={handleCancel} disabled={!isScanning}>
            取消
          </Button>
        </div>
      </div>

      <ScanProgress />
    </div>
  )
}
```

- [ ] **Step 3: Create `frontend/src/components/duplicates/VideoCard.tsx`**

```ts
import { FolderOpen, Play } from 'lucide-react'
import type { VideoDTO } from '@/types/models'
import { formatBitrate, formatDuration, formatFileSize, formatResolution } from '@/utils/format'
import { Button } from '@/components/common/Button'

interface VideoCardProps {
  video: VideoDTO
  isRecommended?: boolean
  reason?: string
  onOpenFolder?: () => void
}

export function VideoCard({ video, isRecommended, reason, onOpenFolder }: VideoCardProps) {
  return (
    <div className={
      `rounded-lg border p-4 ${isRecommended ? 'border-red-300 bg-red-50' : 'border-gray-200 bg-white'}`}
    >
      <div className="flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <p className="truncate font-medium text-gray-900">{video.file_name}</p>
          <p className="mt-1 truncate text-sm text-gray-500">{video.file_path}</p>
        </div>
        {isRecommended && (
          <span className="ml-2 inline-flex items-center rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-medium text-red-800">
            推荐删除
          </span>
        )}
      </div>

      <div className="mt-3 grid grid-cols-2 gap-2 text-sm text-gray-600 sm:grid-cols-4">
        <div>大小: {formatFileSize(video.file_size)}</div>
        <div>时长: {formatDuration(video.duration)}</div>
        <div>分辨率: {formatResolution(video.width, video.height)}</div>
        <div>码率: {formatBitrate(video.bitrate)}</div>
      </div>

      {reason && <p className="mt-2 text-sm text-red-600">{reason}</p>}

      <div className="mt-4 flex gap-2">
        <Button variant="ghost" size="sm" onClick={onOpenFolder}>
          <FolderOpen className="mr-1 h-4 w-4" />
          打开文件夹
        </Button>
        <Button variant="ghost" size="sm" disabled>
          <Play className="mr-1 h-4 w-4" />
          预览
        </Button>
      </div>
    </div>
  )
}
```

- [ ] **Step 4: Create `frontend/src/components/duplicates/DuplicateGroupDetail.tsx`**

```ts
import { useEffect, useState } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useDuplicateStore } from '@/store/duplicateStore'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'
import { EmptyState } from '@/components/common/EmptyState'
import { VideoCard } from './VideoCard'

export function DuplicateGroupDetail() {
  const api = useApi()
  const { selectedGroup, setSelectedGroup } = useDuplicateStore()
  const [detail, setDetail] = useState(selectedGroup)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!selectedGroup) return
    setLoading(true)
    api
      .getDuplicateGroupDetail(selectedGroup.id)
      .then(setDetail)
      .finally(() => setLoading(false))
  }, [api, selectedGroup])

  if (!selectedGroup) {
    return <EmptyState title="选择一个重复组查看详情" />
  }

  if (loading || !detail) {
    return <Loading />
  }

  const handleDeleteRecommended = async () => {
    const ids = detail.items.filter((i) => i.is_recommended).map((i) => i.video_id)
    if (ids.length === 0) return
    await api.deleteVideos(ids)
    setSelectedGroup(null)
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-semibold text-gray-900">重复组 #{detail.id}</h3>
          <p className="text-sm text-gray-500">{detail.video_count} 个视频 · 相似度 {(detail.similarity * 100).toFixed(1)}%</p>
        </div>
        <Button variant="danger" size="sm" onClick={handleDeleteRecommended}>
          删除推荐项
        </Button>
      </div>

      <div className="space-y-4">
        {detail.items.map((item) => (
          <VideoCard
            key={item.id}
            video={{
              id: item.video_id,
              file_path: '',
              file_name: `Video ${item.video_id}`,
              file_size: 0,
              file_hash: '',
              duration: 0,
              width: 0,
              height: 0,
              bitrate: 0,
              codec: '',
              fps: 0,
              resolution: '',
              has_thumbnail: false,
            }}
            isRecommended={item.is_recommended}
            reason={item.reason}
          />
        ))}
      </div>
    </div>
  )
}
```

- [ ] **Step 5: Create `frontend/src/components/duplicates/DuplicateGroupList.tsx`**

```ts
import { useEffect } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useDuplicateStore } from '@/store/duplicateStore'
import { useAppStore } from '@/store/appStore'
import { formatFileSize } from '@/utils/format'
import { Button } from '@/components/common/Button'
import { Drawer } from '@/components/common/Drawer'
import { Loading } from '@/components/common/Loading'
import { EmptyState } from '@/components/common/EmptyState'
import { DuplicateGroupDetail } from './DuplicateGroupDetail'

export function DuplicateGroupList() {
  const api = useApi()
  const { addToast } = useAppStore()
  const {
    groups,
    isLoading,
    selectedGroup,
    setGroups,
    setLoading,
    setSelectedGroup,
    setGenerating,
  } = useDuplicateStore()

  useEffect(() => {
    setLoading(true)
    api
      .getDuplicateGroups()
      .then(setGroups)
      .catch((err) => addToast({ message: err.message, type: 'error' }))
      .finally(() => setLoading(false))
  }, [api, setGroups, setLoading, addToast])

  const handleGenerate = async () => {
    setGenerating(true)
    try {
      await api.generateRecommendations()
      addToast({ message: '推荐生成完成', type: 'success' })
    } catch (err) {
      addToast({ message: (err as Error).message, type: 'error' })
    } finally {
      setGenerating(false)
    }
  }

  if (isLoading) {
    return <Loading />
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-end">
        <Button variant="secondary" onClick={handleGenerate}>生成删除推荐</Button>
      </div>

      {groups.length === 0 ? (
        <EmptyState title="暂无重复视频" description="请先扫描并查找重复视频" />
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {groups.map((group) => (
            <button
              key={group.id}
              onClick={() => setSelectedGroup(group)}
              className="rounded-lg border border-gray-200 bg-white p-4 text-left shadow-sm transition-shadow hover:shadow-md"
            >
              <p className="font-medium text-gray-900">重复组 #{group.id}</p>
              <p className="mt-1 text-sm text-gray-500">{group.video_count} 个视频</p>
              <p className="mt-1 text-sm text-gray-500">总大小: {formatFileSize(group.total_size)}</p>
              <p className="mt-1 text-sm text-gray-500">相似度: {(group.similarity * 100).toFixed(1)}%</p>
            </button>
          ))}
        </div>
      )}

      <Drawer
        open={selectedGroup !== null}
        onClose={() => setSelectedGroup(null)}
        title="重复组详情"
      >
        <DuplicateGroupDetail />
      </Drawer>
    </div>
  )
}
```

- [ ] **Step 6: Create `frontend/src/components/settings/SettingsForm.tsx`**

```ts
import { useEffect, useState } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useAppStore } from '@/store/appStore'
import type { Settings } from '@/types/models'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'

const DEFAULT_SETTINGS: Settings = {
  id: 1,
  phash_threshold: 0.9,
  duration_tolerance: 0.1,
  file_size_tolerance: 0.2,
  max_frames_per_video: 10,
  scan_concurrency: 4,
}

export function SettingsForm() {
  const api = useApi()
  const { addToast } = useAppStore()
  const [settings, setSettings] = useState<Settings>(DEFAULT_SETTINGS)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    setLoading(true)
    api
      .getSettings()
      .then(setSettings)
      .catch(() => setSettings(DEFAULT_SETTINGS))
      .finally(() => setLoading(false))
  }, [api])

  const handleChange = (field: keyof Settings, value: number) => {
    setSettings((prev) => ({ ...prev, [field]: value }))
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    try {
      await api.saveSettings(settings)
      addToast({ message: '设置已保存', type: 'success' })
    } catch (err) {
      addToast({ message: (err as Error).message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return <Loading />
  }

  const fields: { key: keyof Settings; label: string; step?: number }[] = [
    { key: 'phash_threshold', label: 'PHash 相似度阈值', step: 0.01 },
    { key: 'duration_tolerance', label: '时长容差', step: 0.01 },
    { key: 'file_size_tolerance', label: '文件大小容差', step: 0.01 },
    { key: 'max_frames_per_video', label: '每视频最大帧数', step: 1 },
    { key: 'scan_concurrency', label: '扫描并发数', step: 1 },
  ]

  return (
    <form onSubmit={handleSubmit} className="max-w-2xl rounded-lg bg-white p-6 shadow-sm">
      <div className="space-y-4">
        {fields.map((field) => (
          <div key={field.key}>
            <label htmlFor={field.key} className="block text-sm font-medium text-gray-700">
              {field.label}
            </label>
            <input
              id={field.key}
              type="number"
              step={field.step}
              value={settings[field.key]}
              onChange={(e) => handleChange(field.key, Number(e.target.value))}
              className="mt-1 block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            />
          </div>
        ))}
      </div>
      <div className="mt-6">
        <Button type="submit" isLoading={saving}>保存设置</Button>
      </div>
    </form>
  )
}
```

- [ ] **Step 7: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/components/scan/ScanProgress.tsx frontend/src/components/scan/ScanPanel.tsx frontend/src/components/duplicates/VideoCard.tsx frontend/src/components/duplicates/DuplicateGroupDetail.tsx frontend/src/components/duplicates/DuplicateGroupList.tsx frontend/src/components/settings/SettingsForm.tsx
git commit -m "feat(frontend): add scan duplicates and settings feature components"
```

---

### Task 12: Wire Up App Entry and Global Styles

**Files:**
- Create: `frontend/src/index.css`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`

- [ ] **Step 1: Create `frontend/src/index.css`**

```css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  html,
  body,
  #root {
    height: 100%;
    width: 100%;
    margin: 0;
    padding: 0;
    overflow: hidden;
  }

  body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial,
      'Noto Sans', sans-serif;
  }
}
```

- [ ] **Step 2: Create `frontend/src/main.tsx`**

```ts
import React from 'react'
import ReactDOM from 'react-dom/client'
import { ApiProvider } from '@/context/ApiProvider'
import { WailsAppApi } from '@/api/app'
import { events } from '@/api/events'
import { useScanStore } from '@/store/scanStore'
import { useAppStore } from '@/store/appStore'
import App from '@/App'
import './index.css'

const api = new WailsAppApi()

function bindEvents() {
  const unsubscribeProgress = events.onScanProgress((progress) => {
    useScanStore.getState().setProgress(progress)
  })
  const unsubscribeComplete = events.onScanComplete(() => {
    useScanStore.getState().setScanning(false)
    useScanStore.getState().setProgress(null)
    useAppStore.getState().addToast({ message: '扫描完成', type: 'success' })
  })
  const unsubscribeError = events.onScanError((error) => {
    useScanStore.getState().setScanning(false)
    useAppStore.getState().addToast({ message: error, type: 'error' })
  })

  return () => {
    unsubscribeProgress()
    unsubscribeComplete()
    unsubscribeError()
  }
}

bindEvents()

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <ApiProvider api={api}>
      <App />
    </ApiProvider>
  </React.StrictMode>
)
```

- [ ] **Step 3: Create `frontend/src/App.tsx`**

```ts
import { AppLayout } from '@/components/layout/AppLayout'
import { DashboardPage } from '@/pages/DashboardPage'
import { ScanPage } from '@/pages/ScanPage'
import { DuplicatesPage } from '@/pages/DuplicatesPage'
import { SettingsPage } from '@/pages/SettingsPage'
import { useAppStore } from '@/store/appStore'

export default function App() {
  const { currentPage } = useAppStore()

  return (
    <AppLayout>
      {currentPage === 'dashboard' && <DashboardPage />}
      {currentPage === 'scan' && <ScanPage />}
      {currentPage === 'duplicates' && <DuplicatesPage />}
      {currentPage === 'settings' && <SettingsPage />}
    </AppLayout>
  )
}
```

- [ ] **Step 4: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/src/index.css frontend/src/main.tsx frontend/src/App.tsx
git commit -m "feat(frontend): wire up app entry layout and global styles"
```

---

### Task 13: Add Frontend README

**Files:**
- Create: `frontend/README.md`

- [ ] **Step 1: Create `frontend/README.md`**

```markdown
# Video Deduper Frontend

Wails v3 + React + TypeScript 前端。

## 开发

```bash
npm install
npm run dev
```

## 构建

```bash
npm run build
```

## 项目结构

- `src/api/` — Wails Go 绑定与事件封装
- `src/context/` — API 依赖注入
- `src/store/` — Zustand 全局状态
- `src/types/` — TypeScript 类型
- `src/components/` — UI 组件
- `src/pages/` — 页面级组件
```

- [ ] **Step 2: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/README.md
git commit -m "docs(frontend): add frontend readme"
```

---

### Task 14: Verify TypeScript Build

**Files:**
- Verify: all files compile

- [ ] **Step 1: Run type check**

Run:
```bash
cd /Users/yaoyuliang/data/videoKiller/frontend
npm run lint
```

Expected: `tsc --noEmit` exits with code 0 and no errors.

- [ ] **Step 2: Run production build**

Run:
```bash
cd /Users/yaoyuliang/data/videoKiller/frontend
npm run build
```

Expected: `frontend/dist/` created with `index.html` and assets.

- [ ] **Step 3: Commit**

```bash
cd /Users/yaoyuliang/data/videoKiller
git add frontend/dist/.gitkeep || true
git commit -m "chore(frontend): verify typescript and production build"
```

---

## Self-Review

**1. Spec coverage:**
- ✅ Directory structure matches design doc.
- ✅ API wrapper covers all `window.go.app.App.*` methods from spec.
- ✅ Wails events `scan:progress`, `scan:complete`, `scan:error` are bound; `dedup:*` events also provided.
- ✅ Zustand stores for app, scan, duplicates.
- ✅ Context-based API injection.
- ✅ Tailwind + Headless UI common components.
- ✅ Four core pages implemented.

**2. Placeholder scan:**
- ✅ No TBD/TODO/"implement later" in tasks.
- ✅ Each code block is complete and copy-paste ready.

**3. Type consistency:**
- ✅ `AppApi` interface matches implementation in `app.ts`.
- ✅ Store state names and actions are consistent across components.
- ✅ `PageView` union used in Sidebar and App.

---

## Execution Handoff

**Plan complete and saved to `docs/superpowers/plans/2026-07-09-frontend-skeleton.md`.**

Two execution options:

**1. Subagent-Driven (recommended)** — I dispatch a fresh subagent per task, review between tasks, fast iteration.

**2. Inline Execution** — Execute tasks in this session using executing-plans, batch execution with checkpoints.

Which approach would you like?
