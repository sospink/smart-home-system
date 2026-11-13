import { getSessionStorage, fetchRouteParamsLocation, JSONParse } from '@/utils'
import { ResultEnum } from '@/enums/httpEnum'
import { StorageEnum } from '@/enums/storageEnum'
import { ChartEditStorage } from '@/store/modules/chartEditStore/chartEditStore.d'
import { fetchProjectApi } from '@/api/path'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'

const chartEditStore = useChartEditStore()

export interface ChartEditStorageType extends ChartEditStorage {
  id: string
  isRelease?: boolean
}

const applyPreviewStorage = (storage: ChartEditStorageType) => {
  const { editCanvasConfig, requestGlobalConfig, componentList } = storage
  if (!editCanvasConfig || !requestGlobalConfig || !Array.isArray(componentList)) {
    throw new Error('大屏画布数据不完整，请返回设计器重新保存')
  }
  chartEditStore.editCanvasConfig = editCanvasConfig
  chartEditStore.requestGlobalConfig = requestGlobalConfig
  chartEditStore.componentList = componentList
  return storage
}

// 根据路由 id 获取存储数据的信息
export const getSessionStorageInfo = async (allowLocalStorage = true) => {
  const id = fetchRouteParamsLocation()
  const storageList: ChartEditStorageType[] = getSessionStorage(StorageEnum.GO_CHART_STORAGE_LIST)
  const localStorageIndex = storageList?.findIndex(e => e.id === id.toString()) ?? -1

  // 草稿预览可使用设计器内存画布，但必须先确认项目仍存在且当前会话仍有读取权限。
  if (allowLocalStorage && localStorageIndex >= 0) {
    const res = await fetchProjectApi({ projectId: id })
    if (!res || res.code !== ResultEnum.SUCCESS) {
      throw new Error(res?.message || '大屏项目不存在或已被删除')
    }
    return applyPreviewStorage(storageList[localStorageIndex])
  }

  // 是否本地预览
  const res = await fetchProjectApi({ projectId: id })
  if (res && res.code === ResultEnum.SUCCESS) {
    const { content, state } = res.data
    if (state === -1) {
      return { id, isRelease: false }
    }
    if (!content || !content.trim()) throw new Error('当前大屏项目还没有可预览的画布内容')
    return applyPreviewStorage({ ...JSONParse(content), id })
  }
  throw new Error(res?.message || '大屏项目不存在或已被删除')
}
