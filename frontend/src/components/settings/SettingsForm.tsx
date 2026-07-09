import { useEffect, useState } from 'react'
import { useApi } from '@/context/ApiProvider'
import { useAppStore } from '@/store/appStore'
import type { Settings } from '@/types/models'
import { Button } from '@/components/common/Button'
import { Loading } from '@/components/common/Loading'

const DEFAULT_SETTINGS: Settings = {
  id: 1,
  phash_threshold: 0.9,
  duration_tolerance: 0.1,
  file_size_tolerance: 0.2,
  max_frames_per_video: 10,
  scan_concurrency: 4,
}

export function SettingsForm() {
  const api = useApi()
  const { addToast } = useAppStore()
  const [settings, setSettings] = useState<Settings>(DEFAULT_SETTINGS)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    setLoading(true)
    api
      .getSettings()
      .then(setSettings)
      .catch(() => setSettings(DEFAULT_SETTINGS))
      .finally(() => setLoading(false))
  }, [api])

  const handleChange = (field: keyof Settings, value: number) => {
    setSettings((prev) => ({ ...prev, [field]: value }))
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    try {
      await api.saveSettings(settings)
      addToast({ message: '设置已保存', type: 'success' })
    } catch (err) {
      addToast({ message: (err as Error).message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return <Loading />
  }

  const fields: { key: keyof Settings; label: string; step?: number }[] = [
    { key: 'phash_threshold', label: 'PHash 相似度阈值', step: 0.01 },
    { key: 'duration_tolerance', label: '时长容差', step: 0.01 },
    { key: 'file_size_tolerance', label: '文件大小容差', step: 0.01 },
    { key: 'max_frames_per_video', label: '每视频最大帧数', step: 1 },
    { key: 'scan_concurrency', label: '扫描并发数', step: 1 },
  ]

  return (
    <form
      onSubmit={handleSubmit}
      className="max-w-2xl rounded-apple-xl border border-white/60 bg-white/80 backdrop-blur-apple p-6 shadow-apple"
    >
      <div className="space-y-5">
        {fields.map((field) => (
          <div key={field.key}>
            <label htmlFor={field.key} className="block text-sm font-medium text-[#1d1d1f]">
              {field.label}
            </label>
            <input
              id={field.key}
              type="number"
              step={field.step}
              value={settings[field.key]}
              onChange={(e) => handleChange(field.key, Number(e.target.value))}
              className="mt-1.5 block w-full rounded-xl border border-[#d1d1d6] bg-[#f5f5f7] px-3.5 py-2.5 text-sm text-[#1d1d1f] focus:border-apple-blue focus:bg-white focus:outline-none transition-colors"
            />
          </div>
        ))}
      </div>
      <div className="mt-8">
        <Button type="submit" isLoading={saving}>保存设置</Button>
      </div>
    </form>
  )
}
