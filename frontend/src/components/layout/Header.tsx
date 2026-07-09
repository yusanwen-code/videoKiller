import { Menu } from 'lucide-react'
import { useAppStore } from '@/store/appStore'
import { Button } from '@/components/common/Button'

export function Header() {
  const { toggleSidebar } = useAppStore()

  return (
    <header className="flex h-14 items-center border-b border-[#e5e5ea] bg-white/70 px-4 backdrop-blur-apple">
      <Button variant="ghost" size="sm" onClick={toggleSidebar} className="text-[#636366] hover:text-[#1d1d1f]">
        <Menu className="h-5 w-5" />
      </Button>
      <h1 className="ml-4 text-lg font-semibold tracking-tight text-[#1d1d1f]">视频去重工具</h1>
    </header>
  )
}
