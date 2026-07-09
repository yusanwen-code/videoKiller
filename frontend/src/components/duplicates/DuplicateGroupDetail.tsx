import { useEffect, useState } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useDuplicateStore } from '@/store/duplicateStore'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'
import { EmptyState } from '@/components/common/EmptyState'
import { VideoCard } from './VideoCard'

export function DuplicateGroupDetail() {
  const api = useApi()
  const { selectedGroup, setSelectedGroup } = useDuplicateStore()
  const [detail, setDetail] = useState(selectedGroup)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!selectedGroup) return
    setLoading(true)
    api
      .getDuplicateGroupDetail(selectedGroup.id)
      .then(setDetail)
      .finally(() => setLoading(false))
  }, [api, selectedGroup])

  if (!selectedGroup) {
    return <EmptyState title="选择一个重复组查看详情" />
  }

  if (loading || !detail) {
    return <Loading />
  }

  const handleDeleteRecommended = async () => {
    const ids = detail.items.filter((i) => i.is_recommended).map((i) => i.video_id)
    if (ids.length === 0) return
    await api.deleteVideos(ids)
    setSelectedGroup(null)
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-semibold tracking-tight text-[#1d1d1f]">重复组 #{detail.id}</h3>
          <p className="text-sm text-[#86868b]">{detail.video_count} 个视频 · 相似度 {(detail.similarity * 100).toFixed(1)}%</p>
        </div>
        <Button variant="danger" size="sm" onClick={handleDeleteRecommended}>
          删除推荐项
        </Button>
      </div>

      <div className="space-y-4">
        {detail.items.map((item) => (
          <VideoCard
            key={item.id}
            video={{
              id: item.video_id,
              file_path: '',
              file_name: `Video ${item.video_id}`,
              file_size: 0,
              file_hash: '',
              duration: 0,
              width: 0,
              height: 0,
              bitrate: 0,
              codec: '',
              fps: 0,
              resolution: '',
              has_thumbnail: false,
            }}
            isRecommended={item.is_recommended}
            reason={item.reason}
          />
        ))}
      </div>
    </div>
  )
}
