import { create } from 'zustand'
import type { ScanProgress, ScanRecord } from '@/types/models'

interface ScanState {
  isScanning: boolean
  isFindingDuplicates: boolean
  progress: ScanProgress | null
  history: ScanRecord[]
  setScanning: (scanning: boolean) => void
  setFindingDuplicates: (finding: boolean) => void
  setProgress: (progress: ScanProgress | null) => void
  updateHistory: (records: ScanRecord[]) => void
  addHistoryRecord: (record: ScanRecord) => void
}

export const useScanStore = create<ScanState>((set) => ({
  isScanning: false,
  isFindingDuplicates: false,
  progress: null,
  history: [],
  setScanning: (scanning) => set({ isScanning: scanning }),
  setFindingDuplicates: (finding) => set({ isFindingDuplicates: finding }),
  setProgress: (progress) => set({ progress }),
  updateHistory: (history) => set({ history }),
  addHistoryRecord: (record) =>
    set((state) => ({
      history: [record, ...state.history],
    })),
}))
