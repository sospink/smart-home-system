<template>
  <div class="capsule-panel">
    <div class="capsule-panel__header">
      <div class="capsule-panel__title">{{ state.title }}</div>
      <div class="capsule-panel__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="capsule-panel__rows">
      <div v-for="item in state.dataset" :key="item.label" class="capsule-panel__row">
        <div class="capsule-panel__meta">
          <span class="capsule-panel__name">{{ item.label }}</span>
          <span class="capsule-panel__rate">{{ item.rate }}%</span>
        </div>
        <div class="capsule-panel__bar">
          <div class="capsule-panel__fill" :style="{ width: `${item.rate}%` }"></div>
        </div>
        <div class="capsule-panel__stats">
          <span>在线 {{ item.online }}</span>
          <span>离线 {{ item.offline }}</span>
          <span>异常 {{ item.warning }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PropType, reactive, watch } from 'vue'
import { CreateComponentType } from '@/packages/index.d'
import { useChartDataFetch } from '@/hooks'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'

const props = defineProps({
  chartConfig: {
    type: Object as PropType<CreateComponentType>,
    required: true
  }
})

const state = reactive({
  title: '',
  subtitle: '',
  dataset: [] as any[]
})

const applyData = (payload: any) => {
  if (payload && typeof payload === 'object' && !Array.isArray(payload)) {
    state.title = payload.title ?? props.chartConfig.option.title ?? ''
    state.subtitle = payload.subtitle ?? props.chartConfig.option.subtitle ?? ''
    state.dataset = Array.isArray(payload.dataset) ? payload.dataset : []
    return
  }
  state.title = props.chartConfig.option.title ?? ''
  state.subtitle = props.chartConfig.option.subtitle ?? ''
  state.dataset = Array.isArray(payload) ? payload : []
}

watch(
  () => props.chartConfig.option,
  newData => applyData(newData),
  { deep: true, immediate: true }
)

useChartDataFetch(props.chartConfig, useChartEditStore, (newData: any) => {
  applyData(newData)
})
</script>

<style scoped>
.capsule-panel {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top left, rgba(87, 198, 255, 0.14), transparent 46%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.capsule-panel__header {
  margin-bottom: 14px;
}

.capsule-panel__title,
.capsule-panel__subtitle,
.capsule-panel__name,
.capsule-panel__rate,
.capsule-panel__stats span {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.capsule-panel__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
}

.capsule-panel__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.capsule-panel__rows {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.capsule-panel__row {
  padding: 10px 12px;
  border: 1px solid rgba(86, 142, 255, 0.18);
  background: rgba(8, 16, 31, 0.62);
}

.capsule-panel__meta,
.capsule-panel__stats {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}

.capsule-panel__meta {
  margin-bottom: 8px;
  color: #eaf3ff;
  font-size: 13px;
}

.capsule-panel__rate {
  color: #6fd7ff;
  font-weight: 600;
}

.capsule-panel__bar {
  position: relative;
  height: 10px;
  border-radius: 999px;
  background: rgba(24, 46, 78, 0.92);
  overflow: hidden;
}

.capsule-panel__fill {
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #57c6ff 0%, #73f0ff 100%);
  box-shadow: 0 0 16px rgba(87, 198, 255, 0.35);
}

.capsule-panel__stats {
  margin-top: 8px;
  color: rgba(194, 216, 255, 0.8);
  font-size: 12px;
}
</style>
