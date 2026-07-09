import { ScanPanel } from '@/components/scan/ScanPanel'

export function ScanPage() {
  return (
    <div className="space-y-6 max-w-6xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight text-[#1d1d1f]">扫描目录</h2>
        <p className="mt-1 text-sm text-[#86868b]">选择视频目录并开始扫描</p>
      </div>
      <ScanPanel />
    </div>
  )
}
