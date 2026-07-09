import { create } from 'zustand'
import type {
  DeleteRecommendationDTO,
  DuplicateGroupDTO,
} from '@/types/models'

interface DuplicateState {
  groups: DuplicateGroupDTO[]
  selectedGroup: DuplicateGroupDTO | null
  recommendations: DeleteRecommendationDTO[]
  isLoading: boolean
  isGenerating: boolean
  setGroups: (groups: DuplicateGroupDTO[]) => void
  setSelectedGroup: (group: DuplicateGroupDTO | null) => void
  setRecommendations: (recommendations: DeleteRecommendationDTO[]) => void
  setLoading: (loading: boolean) => void
  setGenerating: (generating: boolean) => void
}

export const useDuplicateStore = create<DuplicateState>((set) => ({
  groups: [],
  selectedGroup: null,
  recommendations: [],
  isLoading: false,
  isGenerating: false,
  setGroups: (groups) => set({ groups }),
  setSelectedGroup: (selectedGroup) => set({ selectedGroup }),
  setRecommendations: (recommendations) => set({ recommendations }),
  setLoading: (isLoading) => set({ isLoading }),
  setGenerating: (isGenerating) => set({ isGenerating }),
}))
