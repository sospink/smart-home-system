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
          <span class="capsule-panel__rate" :data-fresh="item.snapshotFresh !== false">
            {{ item.snapshotFresh === false ? '当前未知' : `${item.rate}%` }}
          </span>
        </div>
        <div class="capsule-panel__bar">
          <div
            class="capsule-panel__fill"
            :data-fresh="item.snapshotFresh !== false"
            :style="{ width: `${item.snapshotFresh === false ? 0 : item.rate}%` }"
          ></div>
        </div>
        <div class="capsule-panel__stats">
          <span>{{ item.snapshotFresh === false ? '历史在线' : '在线' }} {{ item.online }}</span>
          <span>{{ item.snapshotFresh === false ? '历史离线' : '离线' }} {{ item.offline }}</span>
          <span>{{ item.snapshotFresh === false ? '历史异常' : '异常' }} {{ item.warning }}</span>
        </div>
      </div>
      <div v-if="state.dataset.length === 0" class="capsule-panel__empty">{{ state.subtitle || '当前没有真实设备分类数据' }}</div>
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
  padding: 14px 16px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top left, rgba(87, 198, 255, 0.14), transparent 46%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.capsule-panel__header {
  margin-bottom: 8px;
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
  line-height: 1.3;
}

.capsule-panel__subtitle {
  margin-top: 3px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
  line-height: 1.3;
}

.capsule-panel__rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.capsule-panel__empty {
  display: flex;
  min-height: 120px;
  align-items: center;
  justify-content: center;
  color: rgba(194, 216, 255, 0.72);
  font-size: 13px;
}

.capsule-panel__row {
  padding: 7px 10px;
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
  margin-bottom: 5px;
  color: #eaf3ff;
  font-size: 13px;
  line-height: 1.3;
}

.capsule-panel__rate {
  color: #6fd7ff;
  font-weight: 600;
}

.capsule-panel__bar {
  position: relative;
  height: 8px;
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

.capsule-panel__rate[data-fresh='false'] {
  color: #9aabc0;
}

.capsule-panel__fill[data-fresh='false'] {
  background: #71849c;
  box-shadow: none;
}

.capsule-panel__stats {
  margin-top: 5px;
  color: rgba(194, 216, 255, 0.8);
  font-size: 12px;
  line-height: 1.3;
}
</style>
