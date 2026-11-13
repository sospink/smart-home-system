<template>
  <div class="env-card">
    <div class="env-card__header">
      <div class="env-card__title">{{ state.title }}</div>
      <div class="env-card__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="env-card__grid">
      <div v-for="item in state.dataset" :key="item.label" class="env-card__item">
        <div class="env-card__item-label">{{ item.label }}</div>
        <div class="env-card__item-value">
          <span>{{ item.value }}</span>
          <em>{{ item.unit }}</em>
        </div>
        <div class="env-card__item-trend">{{ item.trend }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PropType, reactive, watch } from 'vue'
import { useChartDataFetch } from '@/hooks'
import { CreateComponentType } from '@/packages/index.d'
import { useChartEditStore } from '@/store/modules/chartEditStore/chartEditStore'

type MetricItem = { label: string; value: number | string; unit?: string; trend?: string }

const props = defineProps({
  chartConfig: {
    type: Object as PropType<CreateComponentType>,
    required: true
  }
})

const state = reactive({
  title: '',
  subtitle: '',
  dataset: [] as MetricItem[]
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
.env-card {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top right, rgba(87, 198, 255, 0.18), transparent 45%);
  border: 1px solid rgba(96, 168, 255, 0.28);
  box-sizing: border-box;
  overflow: hidden;
}

.env-card__header {
  margin-bottom: 16px;
}

.env-card__title,
.env-card__subtitle,
.env-card__item-label,
.env-card__item-value,
.env-card__item-trend {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.env-card__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 1px;
}

.env-card__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.env-card__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.env-card__item {
  min-width: 0;
  padding: 14px 12px;
  border: 1px solid rgba(86, 142, 255, 0.2);
  background: rgba(8, 16, 31, 0.68);
  box-shadow: inset 0 0 18px rgba(48, 99, 202, 0.1);
}

.env-card__item-label {
  color: rgba(194, 216, 255, 0.75);
  font-size: 12px;
}

.env-card__item-value {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-top: 10px;
  color: #ffffff;
}

.env-card__item-value span {
  font-size: 24px;
  font-weight: 700;
}

.env-card__item-value em {
  color: rgba(194, 216, 255, 0.82);
  font-size: 12px;
  font-style: normal;
}

.env-card__item-trend {
  margin-top: 10px;
  color: #6fd7ff;
  font-size: 12px;
}
</style>
