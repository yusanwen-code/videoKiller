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
  private get app(): any {
    const app = window.go?.app?.App
    if (!app) {
      throw new Error('Wails Go binding not available. Are you running inside Wails?')
    }
    return app
  }

  async selectDirectory(): Promise<string> {
    return this.app.SelectDirectory()
  }

  async startScan(path: string, recursive: boolean): Promise<void> {
    return this.app.StartScan(path, recursive)
  }

  async cancelScan(): Promise<void> {
    return this.app.CancelScan()
  }

  async getScanHistory(): Promise<ScanRecord[]> {
    return this.app.GetScanHistory()
  }

  async findDuplicates(): Promise<void> {
    return this.app.FindDuplicates()
  }

  async getDuplicateGroups(): Promise<DuplicateGroupDTO[]> {
    return this.app.GetDuplicateGroups()
  }

  async getDuplicateGroupDetail(groupID: number): Promise<DuplicateGroupDTO> {
    return this.app.GetDuplicateGroupDetail(groupID)
  }

  async generateRecommendations(): Promise<void> {
    return this.app.GenerateRecommendations()
  }

  async getRecommendedDeletions(): Promise<DeleteRecommendationDTO[]> {
    return this.app.GetRecommendedDeletions()
  }

  async deleteVideos(videoIDs: number[]): Promise<DeleteResult> {
    return this.app.DeleteVideos(videoIDs)
  }

  async restoreVideos(videoIDs: number[]): Promise<void> {
    return this.app.RestoreVideos(videoIDs)
  }

  async emptyTrash(): Promise<void> {
    return this.app.EmptyTrash()
  }

  async getStorageStats(): Promise<StorageStats> {
    return this.app.GetStorageStats()
  }

  async getTotalSpaceSaved(): Promise<number> {
    return this.app.GetTotalSpaceSaved()
  }

  async getSettings(): Promise<Settings> {
    return this.app.GetSettings()
  }

  async saveSettings(settings: Settings): Promise<void> {
    return this.app.SaveSettings(settings)
  }

  async getVideoThumbnail(videoID: number, timestamp: number): Promise<string> {
    return this.app.GetVideoThumbnail(videoID, timestamp)
  }

  async openVideoInFolder(filePath: string): Promise<void> {
    return this.app.OpenVideoInFolder(filePath)
  }
}
