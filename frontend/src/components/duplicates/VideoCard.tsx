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
    <div
      className={`rounded-apple-xl border p-4 transition-shadow hover:shadow-apple ${
        isRecommended
          ? 'border-apple-red/30 bg-apple-red/[0.03]'
          : 'border-[#e5e5ea] bg-white/80 backdrop-blur-apple'
      }`}
    >
      <div className="flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <p className="truncate font-semibold text-[#1d1d1f]">{video.file_name}</p>
          <p className="mt-1 truncate text-sm text-[#86868b]">{video.file_path}</p>
        </div>
        {isRecommended && (
          <span className="ml-3 inline-flex items-center rounded-full bg-apple-red/10 px-2.5 py-1 text-xs font-semibold text-apple-red">
            推荐删除
          </span>
        )}
      </div>

      <div className="mt-4 grid grid-cols-2 gap-2 text-sm text-[#636366] sm:grid-cols-4">
        <div><span className="text-[#86868b]">大小:</span> {formatFileSize(video.file_size)}</div>
        <div><span className="text-[#86868b]">时长:</span> {formatDuration(video.duration)}</div>
        <div><span className="text-[#86868b]">分辨率:</span> {formatResolution(video.width, video.height)}</div>
        <div><span className="text-[#86868b]">码率:</span> {formatBitrate(video.bitrate)}</div>
      </div>

      {reason && <p className="mt-3 text-sm text-apple-red">{reason}</p>}

      <div className="mt-4 flex gap-2">
        <Button variant="ghost" size="sm" onClick={onOpenFolder}>
          <FolderOpen className="mr-1.5 h-4 w-4" />
          打开文件夹
        </Button>
        <Button variant="ghost" size="sm" disabled>
          <Play className="mr-1.5 h-4 w-4" />
          预览
        </Button>
      </div>
    </div>
  )
}
