<template>
  <div class="scene-timeline">
    <div class="scene-timeline__header">
      <div class="scene-timeline__title">{{ state.title }}</div>
      <div class="scene-timeline__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="scene-timeline__list">
      <div v-for="item in state.dataset" :key="`${item.time}-${item.scene}`" class="scene-timeline__item">
        <div class="scene-timeline__time">{{ item.time }}</div>
        <div class="scene-timeline__line"></div>
        <div class="scene-timeline__content">
          <div class="scene-timeline__scene">{{ item.scene }}</div>
          <div class="scene-timeline__detail">{{ item.trigger }}</div>
          <div class="scene-timeline__detail">{{ item.action }}</div>
          <div class="scene-timeline__result" :data-status="item.result">{{ item.result }}</div>
        </div>
      </div>
      <div v-if="state.dataset.length === 0" class="scene-timeline__empty">{{ state.subtitle || '当前没有场景执行记录' }}</div>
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
.scene-timeline {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top left, rgba(111, 215, 255, 0.12), transparent 44%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.scene-timeline__header {
  margin-bottom: 14px;
}

.scene-timeline__title,
.scene-timeline__subtitle,
.scene-timeline__time,
.scene-timeline__scene,
.scene-timeline__detail,
.scene-timeline__result {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.scene-timeline__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
}

.scene-timeline__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.scene-timeline__list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.scene-timeline__empty {
  display: flex;
  min-height: 150px;
  align-items: center;
  justify-content: center;
  color: rgba(194, 216, 255, 0.72);
  font-size: 13px;
}

.scene-timeline__item {
  display: grid;
  grid-template-columns: 62px 20px minmax(0, 1fr);
  gap: 10px;
  align-items: start;
}

.scene-timeline__time {
  color: #6fd7ff;
  font-size: 12px;
  padding-top: 2px;
}

.scene-timeline__line {
  position: relative;
  width: 2px;
  min-height: 72px;
  background: rgba(87, 198, 255, 0.26);
  margin: 0 auto;
}

.scene-timeline__line::before {
  content: '';
  position: absolute;
  top: 0;
  left: 50%;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  transform: translate(-50%, 0);
  background: #57c6ff;
  box-shadow: 0 0 10px rgba(87, 198, 255, 0.45);
}

.scene-timeline__content {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid rgba(86, 142, 255, 0.18);
  background: rgba(8, 16, 31, 0.62);
}

.scene-timeline__scene {
  color: #e8f3ff;
  font-size: 14px;
  font-weight: 600;
}

.scene-timeline__detail {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.82);
  font-size: 12px;
}

.scene-timeline__result {
  margin-top: 8px;
  font-size: 12px;
}

.scene-timeline__result[data-status='成功'] {
  color: #5fe3b2;
}

.scene-timeline__result[data-status='处理中'] {
  color: #ffd46b;
}

.scene-timeline__result[data-status='失败'] {
  color: #ff7f7f;
}
</style>
