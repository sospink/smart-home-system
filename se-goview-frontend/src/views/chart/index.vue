<template>
  <!-- 工作台相关 -->
  <div class="go-chart">
    <div v-if="projectLoading" class="go-chart-project-state">
      <n-spin size="large" />
      <n-text depth="3">正在读取大屏项目...</n-text>
    </div>
    <n-result
      v-else-if="projectError"
      class="go-chart-project-state"
      status="error"
      title="大屏项目无法打开"
      :description="projectError"
    >
      <template #footer>
        <n-space justify="center">
          <n-button type="primary" @click="loadProject">重新加载</n-button>
          <n-button @click="goProjectList">返回项目列表</n-button>
        </n-space>
      </template>
    </n-result>
    <n-layout v-else>
      <layout-header-pro>
        <template #left>
          <header-left-btn></header-left-btn>
        </template>
        <template #center>
          <header-title></header-title>
        </template>
        <template #ri-left>
          <header-right-btn></header-right-btn>
        </template>
      </layout-header-pro>
      <n-layout-content content-style="overflow:hidden; display: flex">
        <div style="overflow:hidden; display: flex">
          <content-charts></content-charts>
          <content-layers></content-layers>
        </div>
        <content-configurations></content-configurations>
      </n-layout-content>
    </n-layout>
  </div>
  <!-- 右键 -->
  <n-dropdown
    v-if="!projectLoading && !projectError"
    placement="bottom-start"
    trigger="manual"
    size="small"
    :x="mousePosition.x"
    :y="mousePosition.y"
    :options="menuOptions"
    :show="chartEditStore.getRightMenuShow"
    :on-clickoutside="onClickOutSide"
    @select="handleMenuSelect"
  ></n-dropdown>
  <!-- 加载蒙层 -->
  <content-load></content-load>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { loadAsyncComponent, routerTurnByName } from '@/utils'
import { LayoutHeaderPro } from '@/layout/components/LayoutHeaderPro'
import { useContextMenu } from './hooks/useContextMenu.hook'
import { useSync } from './hooks/useSync.hook'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'
import { useChartHistoryStore } from '@/store/modules/chartHistoryStore/chartHistoryStore'
import { GOVIEW_PROJECT_INVALID_EVENT } from '@/api/http'
import { PageEnum } from '@/enums/pageEnum'

const chartHistoryStoreStore = useChartHistoryStore()
const chartEditStore = useChartEditStore()
const { dataSyncFetch } = useSync()
const projectLoading = ref(true)
const projectError = ref('')

// 记录初始化
chartHistoryStoreStore.canvasInit(chartEditStore.getEditCanvas)

const HeaderLeftBtn = loadAsyncComponent(() => import('./ContentHeader/headerLeftBtn/index.vue'))
const HeaderRightBtn = loadAsyncComponent(() => import('./ContentHeader/headerRightBtn/index.vue'))
const HeaderTitle = loadAsyncComponent(() => import('./ContentHeader/headerTitle/index.vue'))
const ContentLayers = loadAsyncComponent(() => import('./ContentLayers/index.vue'))
const ContentCharts = loadAsyncComponent(() => import('./ContentCharts/index.vue'))
const ContentConfigurations = loadAsyncComponent(() => import('./ContentConfigurations/index.vue'))
const ContentLoad = loadAsyncComponent(() => import('./ContentLoad/index.vue'))

// 右键
const {
  menuOptions,
  onClickOutSide,
  mousePosition,
  handleMenuSelect
} = useContextMenu()

const loadProject = async () => {
  projectLoading.value = true
  projectError.value = ''
  const result = await dataSyncFetch()
  if (!result.success) projectError.value = result.message
  projectLoading.value = false
}

const goProjectList = () => {
  routerTurnByName(PageEnum.BASE_HOME_ITEMS_NAME, true)
}

const handleProjectInvalid = (event: Event) => {
  const detail = (event as CustomEvent<{ message?: string }>).detail
  projectError.value = detail?.message || '大屏项目不存在或已被删除'
  projectLoading.value = false
  chartEditStore.resetProjectCanvasState()
}

onMounted(() => {
  window.addEventListener(GOVIEW_PROJECT_INVALID_EVENT, handleProjectInvalid)
  void loadProject()
})

onBeforeUnmount(() => {
  window.removeEventListener(GOVIEW_PROJECT_INVALID_EVENT, handleProjectInvalid)
})
</script>

<style lang="scss" scoped>
@include go("chart") {
  height: 100vh;
  width: 100vw;
  overflow: hidden;
  @include background-image("background-image");

  .go-chart-project-state {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 16px;
    width: 100%;
    height: 100%;
    padding: 48px;
  }
}
</style>
