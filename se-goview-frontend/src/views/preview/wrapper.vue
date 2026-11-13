<template>
  <div v-if="previewLoading" class="go-preview-project-state">
    <n-spin size="large" />
    <n-text depth="3">正在读取大屏数据...</n-text>
  </div>
  <n-result
    v-else-if="previewError"
    class="go-preview-project-state"
    status="error"
    title="大屏暂时无法展示"
    :description="previewError"
  >
    <template #footer>
      <n-space justify="center">
        <n-button type="primary" @click="loadPreview">重新加载</n-button>
        <n-button @click="goProjectList">返回项目列表</n-button>
      </n-space>
    </template>
  </n-result>
  <n-result
    v-else-if="previewUnpublished"
    class="go-preview-project-state"
    status="warning"
    title="当前大屏尚未发布"
    description="请先在设计器中保存并发布大屏，再打开正式预览。"
  >
    <template #footer>
      <n-button type="primary" @click="goProjectList">返回项目列表</n-button>
    </template>
  </n-result>
  <template v-else-if="previewVisible">
    <n-alert
      v-if="platformDataUnavailable"
      class="go-preview-data-state"
      type="warning"
      :show-icon="true"
      title="平台数据暂不可用，正在自动恢复"
    />
    <preview :key="previewKey"></preview>
  </template>
</template>

<script setup lang="ts">
import { getSessionStorageInfo } from './utils'
import type { ChartEditStorageType } from './index.d'
import { SavePageEnum } from '@/enums/editPageEnum'
import { routerTurnByName, setSessionStorage } from '@/utils'
import { StorageEnum } from '@/enums/storageEnum'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { GOVIEW_PLATFORM_DATA_STATUS_EVENT, GOVIEW_PROJECT_INVALID_EVENT } from '@/api/http'
import { PageEnum } from '@/enums/pageEnum'
import Preview from './index.vue'

const route = useRoute()
const refreshKey = ref(Date.now())
const previewVisible = ref(false)
const previewLoading = ref(true)
const previewError = ref('')
const previewUnpublished = ref(false)
const platformDataUnavailable = ref(false)
const platformDataFailureIds = new Set<string>()
const previewKey = computed(() => `${String(route.params.id || '')}-${refreshKey.value}`)

const resolvePreviewError = (error: unknown) => {
  const responseMessage = (error as any)?.response?.data?.message
  if (typeof responseMessage === 'string' && responseMessage.trim()) return responseMessage
  if (error instanceof Error && error.message.trim()) return error.message
  return '无法连接大屏服务，请检查平台后端和网络连接后重试'
}

const loadPreview = async () => {
  platformDataFailureIds.clear()
  platformDataUnavailable.value = false
  previewVisible.value = false
  previewLoading.value = true
  previewError.value = ''
  previewUnpublished.value = false
  try {
    // 仅设计器同源打开的草稿预览允许使用会话画布，直接访问必须重新校验项目存在和发布状态。
    const storage = await getSessionStorageInfo(Boolean(sameOriginOpener))
    if (!storage) throw new Error('大屏项目数据为空')
    if (storage.isRelease === false) {
      previewUnpublished.value = true
      return
    }
    setSessionStorage(StorageEnum.GO_CHART_STORAGE_LIST, [storage])
    refreshKey.value = Date.now()
    previewVisible.value = true
  } catch (error) {
    previewError.value = resolvePreviewError(error)
  } finally {
    previewLoading.value = false
  }
}

const goProjectList = () => {
  routerTurnByName(PageEnum.BASE_HOME_ITEMS_NAME, true)
}

watch(
  () => route.fullPath,
  async (nextPath, previousPath) => {
    if (nextPath === previousPath) return

    // 切换项目时先卸载旧画布，确保旧组件的数据轮询和窗口监听全部清理。
    previewVisible.value = false
    await nextTick()
    await loadPreview()
  }
)

// 数据变更 -> 组件销毁重建
const listenerArr = [SavePageEnum.JSON, SavePageEnum.CHART_TO_PREVIEW]
let sameOriginOpener: Window | null = null

try {
  if (window.opener && window.opener.location.origin === window.location.origin) {
    sameOriginOpener = window.opener
  }
} catch {
  // 主平台跨域打开已发布预览时不需要监听设计器事件。
  sameOriginOpener = null
}

const refreshPreview = async (e: Event) => {
  const customEvent = e as CustomEvent
  const projectId = String(route.params.id || '')
  setSessionStorage(StorageEnum.GO_CHART_STORAGE_LIST, [{ ...customEvent.detail, id: projectId }])
  refreshKey.value = Date.now()
}

const handleProjectInvalid = (event: Event) => {
  const detail = (event as CustomEvent<{ message?: string }>).detail
  previewVisible.value = false
  previewLoading.value = false
  previewError.value = detail?.message || '大屏项目不存在或已被删除'
}

const handlePlatformDataStatus = (event: Event) => {
  const detail = (event as CustomEvent<{ sourceId?: string; available?: boolean }>).detail
  const sourceId = String(detail?.sourceId || '')
  if (!sourceId) return

  if (detail.available === false) {
    platformDataFailureIds.add(sourceId)
  } else {
    platformDataFailureIds.delete(sourceId)
  }
  platformDataUnavailable.value = platformDataFailureIds.size > 0
}

if (sameOriginOpener) {
  listenerArr.forEach((saveEvent: string) => {
    sameOriginOpener?.addEventListener(saveEvent, refreshPreview)
  })
}

onMounted(() => {
  window.addEventListener(GOVIEW_PROJECT_INVALID_EVENT, handleProjectInvalid)
  window.addEventListener(GOVIEW_PLATFORM_DATA_STATUS_EVENT, handlePlatformDataStatus)
  void loadPreview()
})

onBeforeUnmount(() => {
  window.removeEventListener(GOVIEW_PROJECT_INVALID_EVENT, handleProjectInvalid)
  window.removeEventListener(GOVIEW_PLATFORM_DATA_STATUS_EVENT, handlePlatformDataStatus)
  listenerArr.forEach((saveEvent: string) => {
    sameOriginOpener?.removeEventListener(saveEvent, refreshPreview)
  })
})
</script>

<style lang="scss" scoped>
.go-preview-project-state {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  width: 100vw;
  height: 100vh;
  padding: 48px;
  @include background-image('background-image');
}

.go-preview-data-state {
  position: fixed;
  z-index: 1000;
  top: 16px;
  left: 50%;
  width: min(460px, calc(100vw - 32px));
  transform: translateX(-50%);
}
</style>
