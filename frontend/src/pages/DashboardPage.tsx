import { useEffect } from 'react'
import { HardDrive, Repeat, Trash2, Video } from 'lucide-react'
import { useApi } from '@/context/ApiProvider'
import { useAppStore } from '@/store/appStore'
import { useDuplicateStore } from '@/store/duplicateStore'
import { formatFileSize, cn } from '@/utils/format'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'

function StatCard({
  icon: Icon,
  label,
  value,
  color,
}: {
  icon: typeof Video
  label: string
  value: string
  color: string
}) {
  return (
    <div className="bg-white/80 backdrop-blur-apple rounded-apple-xl p-5 shadow-apple border border-white/60 transition-transform hover:scale-[1.01]">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-xs font-medium text-[#86868b] uppercase tracking-wide">{label}</p>
          <p className="mt-1 text-2xl font-semibold tracking-tight text-[#1d1d1f]">{value}</p>
        </div>
        <div className={cn('rounded-xl p-2.5', color)}>
          <Icon className="h-5 w-5 text-white" strokeWidth={2.5} />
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
      .then(([, groupsData, recs]) => {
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
    <div className="space-y-8 max-w-6xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight text-[#1d1d1f]">概览</h2>
        <p className="mt-1 text-sm text-[#86868b]">查看视频库和重复视频的统计信息</p>
      </div>

      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard icon={Video} label="视频总数" value={String(groups.length)} color="bg-apple-blue" />
        <StatCard icon={Repeat} label="重复组数" value={String(groups.length)} color="bg-apple-indigo" />
        <StatCard icon={Trash2} label="推荐删除" value={String(recommendations.length)} color="bg-apple-orange" />
        <StatCard icon={HardDrive} label="可释放空间" value={formatFileSize(totalRecommendedSize)} color="bg-apple-green" />
      </div>

      <div className="flex gap-3">
        <Button size="lg" onClick={() => setCurrentPage('scan')}>开始扫描</Button>
        <Button size="lg" variant="secondary" onClick={() => setCurrentPage('duplicates')}>
          查看重复视频
        </Button>
      </div>
    </div>
  )
}
