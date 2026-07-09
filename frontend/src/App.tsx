import { AppLayout } from '@/components/layout/AppLayout'
import { DashboardPage } from '@/pages/DashboardPage'
import { ScanPage } from '@/pages/ScanPage'
import { DuplicatesPage } from '@/pages/DuplicatesPage'
import { SettingsPage } from '@/pages/SettingsPage'
import { useAppStore } from '@/store/appStore'

export default function App() {
  const { currentPage } = useAppStore()

  return (
    <AppLayout>
      {currentPage === 'dashboard' && <DashboardPage />}
      {currentPage === 'scan' && <ScanPage />}
      {currentPage === 'duplicates' && <DuplicatesPage />}
      {currentPage === 'settings' && <SettingsPage />}
    </AppLayout>
  )
}
