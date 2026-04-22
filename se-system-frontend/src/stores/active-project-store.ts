import { create } from 'zustand'
import { persist } from 'zustand/middleware'

interface ActiveProjectState {
  activeProjectId: number | null
  setActiveProjectId: (projectId: number | null) => void
}

export const useActiveProjectStore = create<ActiveProjectState>()(
  persist(
    (set) => ({
      activeProjectId: null,
      setActiveProjectId: (projectId) => set({ activeProjectId: projectId }),
    }),
    {
      name: 'smart-home-system-active-project',
    },
  ),
)
