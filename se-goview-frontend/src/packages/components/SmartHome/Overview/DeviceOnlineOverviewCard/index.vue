<template>
  <div class="smart-card">
    <div class="smart-card__header">
      <div class="smart-card__title">{{ state.title }}</div>
      <div class="smart-card__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="smart-card__grid smart-card__grid--compact">
      <div v-for="item in state.dataset" :key="item.label" class="smart-card__metric">
        <div class="smart-card__metric-label">{{ item.label }}</div>
        <div class="smart-card__metric-value">
          <span>{{ item.value }}</span>
          <em>{{ item.unit }}</em>
        </div>
        <div class="smart-card__metric-tone" :data-tone="item.tone">{{ toneTextMap[item.tone] || '正常' }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PropType, reactive, watch } from 'vue'
import { useChartDataFetch } from '@/hooks'
import { CreateComponentType } from '@/packages/index.d'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'

type MetricItem = { label: string; value: number | string; unit?: string; tone?: string }

const props = defineProps({
  chartConfig: {
    type: Object as PropType<CreateComponentType>,
    required: true
  }
})

const toneTextMap: Record<string, string> = {
  success: '运行中',
  warning: '需关注',
  danger: '告警中',
  info: '统计项'
}

const state = reactive({
  title: '',
  subtitle: '',
  dataset: [] as MetricItem[]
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
.smart-card {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top, rgba(57, 137, 255, 0.18), transparent 48%);
  border: 1px solid rgba(96, 168, 255, 0.28);
  box-sizing: border-box;
  overflow: hidden;
}

.smart-card__header {
  margin-bottom: 16px;
}

.smart-card__title,
.smart-card__subtitle,
.smart-card__metric-label,
.smart-card__metric-value,
.smart-card__metric-tone {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.smart-card__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 1px;
}

.smart-card__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.smart-card__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.smart-card__metric {
  min-width: 0;
  padding: 14px 12px;
  border: 1px solid rgba(86, 142, 255, 0.22);
  background: rgba(8, 16, 31, 0.68);
  box-shadow: inset 0 0 24px rgba(48, 99, 202, 0.12);
}

.smart-card__metric-label {
  color: rgba(194, 216, 255, 0.75);
  font-size: 12px;
}

.smart-card__metric-value {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-top: 10px;
  color: #ffffff;
}

.smart-card__metric-value span {
  font-size: 26px;
  font-weight: 700;
  line-height: 1;
}

.smart-card__metric-value em {
  color: rgba(194, 216, 255, 0.82);
  font-size: 12px;
  font-style: normal;
}

.smart-card__metric-tone {
  margin-top: 10px;
  font-size: 12px;
}

.smart-card__metric-tone[data-tone='success'] {
  color: #4fe3a4;
}

.smart-card__metric-tone[data-tone='warning'] {
  color: #ffd46b;
}

.smart-card__metric-tone[data-tone='danger'] {
  color: #ff7f7f;
}

.smart-card__metric-tone[data-tone='info'] {
  color: #74b9ff;
}
</style>
