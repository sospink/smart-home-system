<template>
  <div class="scene-list">
    <div class="scene-list__header">
      <div class="scene-list__title">{{ state.title }}</div>
      <div class="scene-list__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="scene-list__table">
      <div class="scene-list__row scene-list__row--head">
        <span>时间</span>
        <span>场景名</span>
        <span>触发条件</span>
        <span>执行结果</span>
      </div>
      <div v-for="item in state.dataset" :key="`${item.time}-${item.scene}-${item.trigger}`" class="scene-list__row">
        <span>{{ item.time }}</span>
        <span>{{ item.scene }}</span>
        <span>{{ item.trigger }}</span>
        <span :data-status="item.status">{{ item.status }}</span>
      </div>
      <div v-if="state.dataset.length === 0" class="scene-list__empty">{{ state.subtitle || '当前没有场景执行记录' }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PropType, reactive, watch } from 'vue'
import { useChartDataFetch } from '@/hooks'
import { CreateComponentType } from '@/packages/index.d'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'

type SceneRecord = { time: string; scene: string; trigger: string; status: string }

const props = defineProps({
  chartConfig: {
    type: Object as PropType<CreateComponentType>,
    required: true
  }
})

const state = reactive({
  title: '',
  subtitle: '',
  dataset: [] as SceneRecord[]
})

const applyData = (payload: any) => {
  const fallbackDataset = Array.isArray(props.chartConfig.option.dataset) ? props.chartConfig.option.dataset : []
  if (payload && typeof payload === 'object' && !Array.isArray(payload)) {
    state.title = payload.title ?? props.chartConfig.option.title ?? ''
    state.subtitle = payload.subtitle ?? props.chartConfig.option.subtitle ?? ''
    state.dataset = Array.isArray(payload.dataset) ? payload.dataset : fallbackDataset
    return
  }
  state.title = props.chartConfig.option.title ?? ''
  state.subtitle = props.chartConfig.option.subtitle ?? ''
  state.dataset = Array.isArray(payload) ? payload : fallbackDataset
}

watch(
  () => props.chartConfig.option,
  newData => {
    applyData(newData)
  },
  {
    deep: true,
    immediate: true
  }
)

useChartDataFetch(props.chartConfig, useChartEditStore, (newData: any) => {
  applyData(newData)
})
</script>

<style scoped>
.scene-list {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top right, rgba(255, 122, 122, 0.12), transparent 42%);
  border: 1px solid rgba(96, 168, 255, 0.28);
  box-sizing: border-box;
  overflow: hidden;
}

.scene-list__header {
  margin-bottom: 16px;
}

.scene-list__title,
.scene-list__subtitle,
.scene-list__row span {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.scene-list__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 1px;
}

.scene-list__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.scene-list__table {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.scene-list__empty {
  display: flex;
  min-height: 120px;
  align-items: center;
  justify-content: center;
  color: rgba(194, 216, 255, 0.72);
  font-size: 13px;
}

.scene-list__row {
  display: grid;
  grid-template-columns: 68px 1.1fr 1.3fr 92px;
  gap: 10px;
  align-items: center;
  min-width: 0;
  padding: 10px 12px;
  background: rgba(8, 16, 31, 0.62);
  border: 1px solid rgba(86, 142, 255, 0.16);
  color: #e8f3ff;
  font-size: 12px;
}

.scene-list__row--head {
  background: rgba(27, 53, 95, 0.72);
  color: #c7d8ff;
}

.scene-list__row span[data-status='成功'] {
  color: #5fe3b2;
}

.scene-list__row span[data-status='处理中'] {
  color: #ffd46b;
}

.scene-list__row span[data-status='失败'] {
  color: #ff7f7f;
}
</style>
