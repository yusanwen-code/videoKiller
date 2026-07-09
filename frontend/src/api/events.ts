import type { WailsEventCallback } from '@/types/api'
import type { ScanProgress } from '@/types/models'

const EVENTS = {
  SCAN_PROGRESS: 'scan:progress',
  SCAN_COMPLETE: 'scan:complete',
  SCAN_ERROR: 'scan:error',
  DEDUP_PROGRESS: 'dedup:progress',
  DEDUP_COMPLETE: 'dedup:complete',
  DEDUP_ERROR: 'dedup:error',
} as const

function getRuntime() {
  const runtime = window.runtime
  if (!runtime) {
    throw new Error('Wails runtime not available. Are you running inside Wails?')
  }
  return runtime
}

function subscribe<T>(eventName: string, callback: WailsEventCallback<T>): () => void {
  const runtime = getRuntime()
  const unsubscribe = runtime.EventsOn<T>(eventName, callback)
  return () => {
    unsubscribe()
    runtime.EventsOff(eventName)
  }
}

export const events = {
  onScanProgress(callback: WailsEventCallback<ScanProgress>) {
    return subscribe(EVENTS.SCAN_PROGRESS, callback)
  },
  onScanComplete(callback: WailsEventCallback<null>) {
    return subscribe(EVENTS.SCAN_COMPLETE, callback)
  },
  onScanError(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.SCAN_ERROR, callback)
  },
  onDedupProgress(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.DEDUP_PROGRESS, callback)
  },
  onDedupComplete(callback: WailsEventCallback<null>) {
    return subscribe(EVENTS.DEDUP_COMPLETE, callback)
  },
  onDedupError(callback: WailsEventCallback<string>) {
    return subscribe(EVENTS.DEDUP_ERROR, callback)
  },
}
