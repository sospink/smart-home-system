import { create } from 'zustand'
import { persist } from 'zustand/middleware'

import {
  buildBlock,
  defaultCodeMap,
  type CanvasBlock,
  type EditorComponentType,
  type WorkspaceLanguage,
} from '../features/ide/workspace-schema'

interface EditorWorkspaceState {
  projectName: string
  targetType: 'Web' | 'H5'
  activeLanguage: WorkspaceLanguage
  codeMap: Record<WorkspaceLanguage, string>
  blocks: CanvasBlock[]
  selectedBlockId: string | null
  setProjectName: (value: string) => void
  setTargetType: (value: 'Web' | 'H5') => void
  setActiveLanguage: (value: WorkspaceLanguage) => void
  setCode: (language: WorkspaceLanguage, value: string) => void
  replaceBlocks: (blocks: CanvasBlock[], selectedBlockId?: string | null) => void
  addBlock: (type: EditorComponentType) => CanvasBlock
  selectBlock: (id: string | null) => void
  updateSelectedBlock: (patch: Partial<CanvasBlock>) => void
  removeSelectedBlock: () => void
  moveSelectedBlock: (direction: 'up' | 'down') => void
  restoreCodeTemplate: (language: WorkspaceLanguage) => void
}

const initialBlocks = [buildBlock('device-stat'), buildBlock('environment-chart')]

export const useEditorWorkspaceStore = create<EditorWorkspaceState>()(
  persist(
    (set, get) => ({
      projectName: '全屋设备看板',
      targetType: 'Web',
      activeLanguage: 'html',
      codeMap: defaultCodeMap,
      blocks: initialBlocks,
      selectedBlockId: initialBlocks[0]?.id ?? null,
      setProjectName: (value) => set({ projectName: value }),
      setTargetType: (value) => set({ targetType: value }),
      setActiveLanguage: (value) => set({ activeLanguage: value }),
      setCode: (language, value) =>
        set((state) => ({
          codeMap: {
            ...state.codeMap,
            [language]: value,
          },
        })),
      replaceBlocks: (blocks, selectedBlockId) =>
        set(() => ({
          blocks,
          selectedBlockId:
            selectedBlockId === undefined
              ? blocks[0]?.id ?? null
              : selectedBlockId,
        })),
      addBlock: (type) => {
        const block = buildBlock(type)
        set((state) => ({
          blocks: [...state.blocks, block],
          selectedBlockId: block.id,
        }))
        return block
      },
      selectBlock: (id) => set({ selectedBlockId: id }),
      updateSelectedBlock: (patch) => {
        const { selectedBlockId } = get()
        if (!selectedBlockId) {
          return
        }

        set((state) => ({
          blocks: state.blocks.map((block) =>
            block.id === selectedBlockId
              ? {
                  ...block,
                  ...patch,
                }
              : block,
          ),
        }))
      },
      removeSelectedBlock: () => {
        const { selectedBlockId } = get()
        if (!selectedBlockId) {
          return
        }

        set((state) => {
          const nextBlocks = state.blocks.filter((block) => block.id !== selectedBlockId)
          return {
            blocks: nextBlocks,
            selectedBlockId: nextBlocks[0]?.id ?? null,
          }
        })
      },
      moveSelectedBlock: (direction) => {
        const { selectedBlockId } = get()
        if (!selectedBlockId) {
          return
        }

        set((state) => {
          const currentIndex = state.blocks.findIndex((block) => block.id === selectedBlockId)
          const targetIndex = direction === 'up' ? currentIndex - 1 : currentIndex + 1

          if (
            currentIndex === -1 ||
            targetIndex < 0 ||
            targetIndex >= state.blocks.length
          ) {
            return state
          }

          const nextBlocks = [...state.blocks]
          const [current] = nextBlocks.splice(currentIndex, 1)
          nextBlocks.splice(targetIndex, 0, current)

          return {
            blocks: nextBlocks,
          }
        })
      },
      restoreCodeTemplate: (language) =>
        set((state) => ({
          codeMap: {
            ...state.codeMap,
            [language]: defaultCodeMap[language],
          },
        })),
    }),
    {
      name: 'smart-home-system-editor-workspace',
    },
  ),
)
