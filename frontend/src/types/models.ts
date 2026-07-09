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
