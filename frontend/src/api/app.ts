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
