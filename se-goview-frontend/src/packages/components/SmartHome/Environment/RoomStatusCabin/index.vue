<template>
  <div class="room-cabin">
    <div class="room-cabin__header">
      <div class="room-cabin__title">{{ state.title }}</div>
      <div class="room-cabin__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="room-cabin__grid">
      <div v-for="item in state.dataset" :key="item.room" class="room-cabin__card" :data-fresh="item.snapshotFresh !== false">
        <div class="room-cabin__card-top">
          <span class="room-cabin__room">{{ item.room }}</span>
          <span class="room-cabin__status">{{ item.status }}</span>
        </div>
        <div class="room-cabin__metrics">
          <span>{{ item.temp }}</span>
          <span>{{ item.humidity }}</span>
          <span>{{ item.devices }}</span>
        </div>
        <div class="room-cabin__scene">{{ item.scene }}</div>
      </div>
      <div v-if="state.dataset.length === 0" class="room-cabin__empty">{{ state.subtitle || '当前没有真实设备分组数据' }}</div>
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

watch(() => props.chartConfig.option, newData => applyData(newData), { deep: true, immediate: true })
useChartDataFetch(props.chartConfig, useChartEditStore, (newData: any) => applyData(newData))
</script>

<style scoped>
.room-cabin {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top center, rgba(95, 227, 178, 0.12), transparent 48%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.room-cabin__header {
  margin-bottom: 14px;
}

.room-cabin__title,
.room-cabin__subtitle,
.room-cabin__room,
.room-cabin__status,
.room-cabin__metrics span,
.room-cabin__scene {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.room-cabin__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
}

.room-cabin__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.room-cabin__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.room-cabin__empty {
  grid-column: 1 / -1;
  display: flex;
  min-height: 120px;
  align-items: center;
  justify-content: center;
  color: rgba(194, 216, 255, 0.72);
  font-size: 13px;
}

.room-cabin__card {
  padding: 14px 12px;
  border: 1px solid rgba(86, 142, 255, 0.18);
  background: rgba(8, 16, 31, 0.62);
  box-shadow: inset 0 0 18px rgba(48, 99, 202, 0.1);
}

.room-cabin__card-top,
.room-cabin__metrics {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}

.room-cabin__room {
  color: #e8f3ff;
  font-size: 15px;
  font-weight: 600;
}

.room-cabin__status {
  color: #5fe3b2;
  font-size: 12px;
}

.room-cabin__card[data-fresh='false'] .room-cabin__status,
.room-cabin__card[data-fresh='false'] .room-cabin__scene {
  color: #9aabc0;
}

.room-cabin__metrics {
  margin-top: 12px;
  color: rgba(194, 216, 255, 0.82);
  font-size: 12px;
}

.room-cabin__scene {
  margin-top: 10px;
  color: #6fd7ff;
  font-size: 12px;
}
</style>
