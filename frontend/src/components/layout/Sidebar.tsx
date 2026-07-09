import { BarChart3, FolderSearch, Settings, Trash2 } from 'lucide-react'
import { useAppStore, type PageView } from '@/store/appStore'
import { cn } from '@/utils/format'

const navigation: { id: PageView; label: string; icon: typeof BarChart3 }[] = [
  { id: 'dashboard', label: '概览', icon: BarChart3 },
  { id: 'scan', label: '扫描', icon: FolderSearch },
  { id: 'duplicates', label: '重复视频', icon: Trash2 },
  { id: 'settings', label: '设置', icon: Settings },
]

export function Sidebar() {
  const { currentPage, setCurrentPage } = useAppStore()

  return (
    <aside className="flex h-full w-56 flex-col bg-[#f6f6f6] border-r border-[#e5e5ea]">
      <div className="flex h-14 items-center px-5">
        <div className="flex items-center gap-2">
          <div className="h-6 w-6 rounded-lg bg-gradient-to-br from-apple-blue to-apple-indigo flex items-center justify-center">
            <svg className="h-3.5 w-3.5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
              <path strokeLinecap="round" strokeLinejoin="round" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <span className="text-sm font-semibold tracking-tight text-[#1d1d1f]">Video Deduper</span>
        </div>
      </div>

      <nav className="flex-1 space-y-1 px-3 py-3">
        {navigation.map((item) => {
          const Icon = item.icon
          const active = currentPage === item.id
          return (
            <button
              key={item.id}
              onClick={() => setCurrentPage(item.id)}
              className={cn(
                'flex w-full items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-all duration-150',
                active
                  ? 'bg-white text-apple-blue shadow-sm'
                  : 'text-[#636366] hover:bg-[#ececec] hover:text-[#1d1d1f]'
              )}
            >
              <Icon
                className={cn(
                  'h-[18px] w-[18px] transition-colors',
                  active ? 'text-apple-blue' : 'text-[#8e8e93]'
                )}
                strokeWidth={active ? 2.5 : 2}
              />
              {item.label}
            </button>
          )
        })}
      </nav>
    </aside>
  )
}
