import { useEffect } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useDuplicateStore } from '@/store/duplicateStore'
import { useAppStore } from '@/store/appStore'
import { formatFileSize } from '@/utils/format'
import { Button } from '@/components/common/Button'
import { Drawer } from '@/components/common/Drawer'
import { Loading } from '@/components/common/Loading'
import { EmptyState } from '@/components/common/EmptyState'
import { DuplicateGroupDetail } from './DuplicateGroupDetail'

export function DuplicateGroupList() {
  const api = useApi()
  const { addToast } = useAppStore()
  const {
    groups,
    isLoading,
    selectedGroup,
    setGroups,
    setLoading,
    setSelectedGroup,
    setGenerating,
  } = useDuplicateStore()

  useEffect(() => {
    setLoading(true)
    api
      .getDuplicateGroups()
      .then(setGroups)
      .catch((err) => addToast({ message: err.message, type: 'error' }))
      .finally(() => setLoading(false))
  }, [api, setGroups, setLoading, addToast])

  const handleGenerate = async () => {
    setGenerating(true)
    try {
      await api.generateRecommendations()
      addToast({ message: '推荐生成完成', type: 'success' })
    } catch (err) {
      addToast({ message: (err as Error).message, type: 'error' })
    } finally {
      setGenerating(false)
    }
  }

  if (isLoading) {
    return <Loading />
  }

  return (
    <div className="space-y-6 max-w-6xl">
      <div className="flex justify-end">
        <Button variant="secondary" onClick={handleGenerate}>生成删除推荐</Button>
      </div>

      {groups.length === 0 ? (
        <EmptyState title="暂无重复视频" description="请先扫描并查找重复视频" />
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {groups.map((group) => (
            <button
              key={group.id}
              onClick={() => setSelectedGroup(group)}
              className="rounded-apple-xl border border-[#e5e5ea] bg-white/80 backdrop-blur-apple p-5 text-left shadow-apple transition-all hover:shadow-apple-lg hover:scale-[1.01]"
            >
              <div className="flex items-center justify-between">
                <p className="font-semibold text-[#1d1d1f]">重复组 #{group.id}</p>
                <span className="text-xs font-medium text-[#86868b]">{(group.similarity * 100).toFixed(0)}% 相似</span>
              </div>
              <p className="mt-2 text-sm text-[#636366]">{group.video_count} 个视频 · {formatFileSize(group.total_size)}</p>
            </button>
          ))}
        </div>
      )}

      <Drawer
        open={selectedGroup !== null}
        onClose={() => setSelectedGroup(null)}
        title="重复组详情"
      >
        <DuplicateGroupDetail />
      </Drawer>
    </div>
  )
}
