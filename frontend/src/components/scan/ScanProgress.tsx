import { useScanStore } from '@/store/scanStore'

export function ScanProgress() {
  const { progress } = useScanStore()

  if (!progress) return null

  const percent = progress.total > 0 ? Math.round((progress.processed / progress.total) * 100) : 0

  return (
    <div className="bg-white/80 backdrop-blur-apple rounded-apple-xl p-5 shadow-apple border border-white/60">
      <div className="mb-3 flex items-center justify-between">
        <span className="text-sm font-semibold text-[#1d1d1f]">扫描进度</span>
        <span className="text-sm font-medium text-[#86868b]">{progress.processed} / {progress.total} ({percent}%)</span>
      </div>
      <div className="h-2 w-full overflow-hidden rounded-full bg-[#e5e5ea]">
        <div
          className="h-full rounded-full bg-apple-blue transition-all duration-300"
          style={{ width: `${percent}%` }}
        />
      </div>
      <p className="mt-3 truncate text-sm text-[#636366]">{progress.current}</p>
      {progress.error && <p className="mt-2 text-sm text-apple-red">{progress.error}</p>}
    </div>
  )
}
