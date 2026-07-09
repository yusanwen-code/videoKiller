import { DuplicateGroupList } from '@/components/duplicates/DuplicateGroupList'

export function DuplicatesPage() {
  return (
    <div className="space-y-6 max-w-6xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight text-[#1d1d1f]">重复视频</h2>
        <p className="mt-1 text-sm text-[#86868b]">查看检测到的重复视频组并管理删除推荐</p>
      </div>
      <DuplicateGroupList />
    </div>
  )
}
