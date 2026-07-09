import React, { useEffect } from 'react'
import ReactDOM from 'react-dom/client'
import { ApiProvider } from '@/context/ApiProvider'
import { WailsAppApi } from '@/api/app'
import { events } from '@/api/events'
import { useScanStore } from '@/store/scanStore'
import { useAppStore } from '@/store/appStore'
import App from '@/App'
import './index.css'

const api = new WailsAppApi()

function EventBindings() {
  useEffect(() => {
    if (typeof window === 'undefined' || !window.runtime) {
      console.warn('Wails runtime not available, skipping event bindings')
      return
    }

    const unsubscribeProgress = events.onScanProgress((progress) => {
      useScanStore.getState().setProgress(progress)
    })
    const unsubscribeComplete = events.onScanComplete(() => {
      useScanStore.getState().setScanning(false)
      useScanStore.getState().setProgress(null)
      useAppStore.getState().addToast({ message: '扫描完成', type: 'success' })
    })
    const unsubscribeError = events.onScanError((error) => {
      useScanStore.getState().setScanning(false)
      useAppStore.getState().addToast({ message: error, type: 'error' })
    })

    return () => {
      unsubscribeProgress()
      unsubscribeComplete()
      unsubscribeError()
    }
  }, [])

  return null
}

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <ApiProvider api={api}>
      <EventBindings />
      <App />
    </ApiProvider>
  </React.StrictMode>
)
