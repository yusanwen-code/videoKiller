import type {
  DeleteRecommendationDTO,
  DeleteResult,
  DuplicateGroupDTO,
  ScanProgress,
  ScanRecord,
  Settings,
  StorageStats,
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
