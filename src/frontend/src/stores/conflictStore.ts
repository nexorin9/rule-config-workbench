import { create } from 'zustand'
import { ConflictDetail } from '../api/apiClient'

interface ConflictState {
  conflicts: ConflictDetail[]
  filters: {
    type?: string
    severity?: string
  }
  selectedConflict: ConflictDetail | null
  loading: boolean
  error: string | null
  setConflicts: (conflicts: ConflictDetail[]) => void
  setFilter: (key: 'type' | 'severity', value: string | undefined) => void
  setSelectedConflict: (conflict: ConflictDetail | null) => void
  setLoading: (loading: boolean) => void
  setError: (error: string | null) => void
}

export const useConflictStore = create<ConflictState>((set) => ({
  conflicts: [],
  filters: {},
  selectedConflict: null,
  loading: false,
  error: null,

  setConflicts: (conflicts) => set({ conflicts }),

  setFilter: (key, value) =>
    set((state) => ({
      filters: { ...state.filters, [key]: value },
    })),

  setSelectedConflict: (conflict) => set({ selectedConflict: conflict }),

  setLoading: (loading) => set({ loading }),

  setError: (error) => set({ error }),
}))