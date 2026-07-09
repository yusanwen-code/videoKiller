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
    <div className="space-y-5 max-w-3xl">
      <div className="bg-white/80 backdrop-blur-apple rounded-apple-xl p-6 shadow-apple border border-white/60">
        <div className="flex items-center gap-3">
          <input
            type="text"
            readOnly
            value={path}
            placeholder="选择要扫描的视频目录"
            className="flex-1 rounded-xl border border-[#d1d1d6] bg-[#f5f5f7] px-4 py-2.5 text-sm text-[#1d1d1f] placeholder:text-[#86868b] focus:border-apple-blue focus:bg-white focus:outline-none transition-colors"
          />
          <Button variant="secondary" onClick={handleSelectDirectory}>
            <FolderOpen className="mr-2 h-4 w-4" />
            选择目录
          </Button>
        </div>

        <div className="mt-5 flex items-center">
          <label className="flex items-center text-sm text-[#636366] cursor-pointer">
            <input
              type="checkbox"
              checked={recursive}
              onChange={(e) => setRecursive(e.target.checked)}
              className="mr-2.5 h-4 w-4 rounded border-[#d1d1d6] text-apple-blue focus:ring-apple-blue/30"
            />
            包含子目录
          </label>
        </div>

        <div className="mt-6 flex gap-3">
          <Button size="lg" onClick={handleStart} isLoading={isScanning} disabled={!path}>
            开始扫描
          </Button>
          <Button size="lg" variant="secondary" onClick={handleCancel} disabled={!isScanning}>
            取消
          </Button>
        </div>
      </div>

      <ScanProgress />
    </div>
  )
}
