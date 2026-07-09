import { SettingsForm } from '@/components/settings/SettingsForm'

export function SettingsPage() {
  return (
    <div className="space-y-6 max-w-6xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight text-[#1d1d1f]">设置</h2>
        <p className="mt-1 text-sm text-[#86868b]">调整去重算法参数</p>
      </div>
      <SettingsForm />
    </div>
  )
}
