<template>
  <div class="pulse-panel">
    <div class="pulse-panel__header">
      <div class="pulse-panel__title">{{ state.title }}</div>
      <div class="pulse-panel__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="pulse-panel__grid">
      <div v-for="item in state.dataset" :key="item.label" class="pulse-panel__item">
        <div class="pulse-panel__ring" :data-tone="item.tone">
          <span>{{ item.value }}</span>
        </div>
        <div class="pulse-panel__meta">
          <div class="pulse-panel__label">{{ item.label }}</div>
          <div class="pulse-panel__note">{{ item.note }}</div>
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
.pulse-panel {
  container-type: inline-size;
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.86) 100%),
    radial-gradient(circle at top right, rgba(255, 122, 122, 0.12), transparent 44%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.pulse-panel__header {
  margin-bottom: 14px;
}

.pulse-panel__title,
.pulse-panel__subtitle,
.pulse-panel__label,
.pulse-panel__note {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.pulse-panel__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
}

.pulse-panel__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.pulse-panel__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.pulse-panel__item {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 12px;
  border: 1px solid rgba(86, 142, 255, 0.18);
  background: rgba(8, 16, 31, 0.62);
}

.pulse-panel__ring {
  position: relative;
  width: 54px;
  height: 54px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #f4f8ff;
  font-size: 18px;
  font-weight: 700;
  border: 2px solid rgba(255, 255, 255, 0.18);
}

.pulse-panel__ring::after {
  content: '';
  position: absolute;
  inset: -8px;
  border-radius: 50%;
  border: 1px solid currentColor;
  opacity: 0.42;
  animation: pulse-wave 1.8s ease-out infinite;
}

.pulse-panel__ring[data-tone='danger'] {
  color: #ff7f7f;
}

.pulse-panel__ring[data-tone='warning'] {
  color: #ffd46b;
}

.pulse-panel__ring[data-tone='success'] {
  color: #5fe3b2;
}

.pulse-panel__meta {
  min-width: 0;
}

.pulse-panel__label {
  color: #e8f3ff;
  font-size: 14px;
  font-weight: 600;
}

.pulse-panel__note {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.82);
  font-size: 12px;
}

@container (max-width: 360px) {
  .pulse-panel {
    padding: 14px 16px;
  }

  .pulse-panel__header {
    margin-bottom: 10px;
  }

  .pulse-panel__title {
    font-size: 18px;
  }

  .pulse-panel__subtitle {
    margin-top: 4px;
  }

  .pulse-panel__grid {
    gap: 8px;
  }

  .pulse-panel__item {
    gap: 8px;
    padding: 8px;
  }

  .pulse-panel__ring {
    width: 42px;
    height: 42px;
    font-size: 16px;
  }

  .pulse-panel__ring::after {
    inset: -5px;
  }

  .pulse-panel__label {
    font-size: 12px;
  }

  .pulse-panel__note {
    margin-top: 4px;
    font-size: 11px;
  }
}

@keyframes pulse-wave {
  0% {
    transform: scale(0.86);
    opacity: 0.5;
  }
  100% {
    transform: scale(1.18);
    opacity: 0;
  }
}
</style>
