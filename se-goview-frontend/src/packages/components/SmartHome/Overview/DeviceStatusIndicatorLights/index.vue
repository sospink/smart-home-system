<template>
  <div class="status-light-panel">
    <div class="status-light-panel__header">
      <div class="status-light-panel__title">{{ state.title }}</div>
      <div class="status-light-panel__subtitle">{{ state.subtitle }}</div>
    </div>
    <div class="status-light-panel__grid">
      <div
        v-for="item in state.dataset"
        :key="item.label"
        class="status-light-panel__item"
        :data-status="resolveStatus(item)"
      >
        <div class="status-light-panel__lamp"></div>
        <div class="status-light-panel__content">
          <div class="status-light-panel__name">{{ item.label }}</div>
          <div class="status-light-panel__desc">{{ item.description || statusTextMap[resolveStatus(item)] }}</div>
        </div>
        <div class="status-light-panel__count">
          <span>{{ item.count ?? item.value ?? '-' }}</span>
          <em>{{ item.statusText || statusTextMap[resolveStatus(item)] }}</em>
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

type StatusLightItem = {
  label: string
  status?: string
  statusText?: string
  count?: number | string
  value?: number | string
  description?: string
}

const props = defineProps({
  chartConfig: {
    type: Object as PropType<CreateComponentType>,
    required: true
  }
})

const statusTextMap: Record<string, string> = {
  online: '在线',
  offline: '离线',
  warning: '告警',
  disabled: '禁用',
  historical: '历史值'
}

const state = reactive({
  title: '',
  subtitle: '',
  dataset: [] as StatusLightItem[]
})

const normalizeDataset = (payload: any) => {
  if (Array.isArray(payload?.dataset)) return payload.dataset
  if (Array.isArray(payload?.device_status)) return payload.device_status
  if (Array.isArray(payload?.items)) return payload.items
  if (Array.isArray(payload)) return payload
  return Array.isArray(props.chartConfig.option.dataset) ? props.chartConfig.option.dataset : []
}

const applyData = (payload: any) => {
  state.title = payload?.title ?? props.chartConfig.option.title ?? ''
  state.subtitle = payload?.subtitle ?? props.chartConfig.option.subtitle ?? ''
  state.dataset = normalizeDataset(payload)
}

const resolveStatus = (item: StatusLightItem) => {
  const status = String(item.status ?? '').toLowerCase()
  if (['online', 'offline', 'warning', 'disabled', 'historical'].includes(status)) return status
  if (Number(item.count ?? item.value ?? 0) <= 0) return 'disabled'
  return 'online'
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
.status-light-panel {
  width: 100%;
  height: 100%;
  padding: 18px 20px;
  box-sizing: border-box;
  overflow: hidden;
  background:
    linear-gradient(180deg, rgba(17, 33, 64, 0.92) 0%, rgba(8, 18, 35, 0.88) 100%),
    radial-gradient(circle at top left, rgba(79, 227, 164, 0.12), transparent 46%);
  border: 1px solid rgba(96, 168, 255, 0.28);
}

.status-light-panel__header {
  margin-bottom: 14px;
}

.status-light-panel__title,
.status-light-panel__subtitle,
.status-light-panel__name,
.status-light-panel__desc,
.status-light-panel__count {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.status-light-panel__title {
  color: #f4f8ff;
  font-size: 20px;
  font-weight: 600;
}

.status-light-panel__subtitle {
  margin-top: 6px;
  color: rgba(194, 216, 255, 0.72);
  font-size: 12px;
}

.status-light-panel__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.status-light-panel__item {
  display: grid;
  grid-template-columns: 22px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 12px;
  border: 1px solid rgba(86, 142, 255, 0.2);
  background: rgba(8, 16, 31, 0.66);
}

.status-light-panel__lamp {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: #4fe3a4;
  box-shadow: 0 0 14px rgba(79, 227, 164, 0.8);
}

.status-light-panel__item[data-status='offline'] .status-light-panel__lamp {
  background: #8ea3bd;
  box-shadow: 0 0 10px rgba(142, 163, 189, 0.54);
}

.status-light-panel__item[data-status='warning'] .status-light-panel__lamp {
  background: #ffd46b;
  box-shadow: 0 0 14px rgba(255, 212, 107, 0.8);
}

.status-light-panel__item[data-status='disabled'] .status-light-panel__lamp {
  background: #ff7f7f;
  box-shadow: 0 0 14px rgba(255, 127, 127, 0.76);
}

.status-light-panel__item[data-status='historical'] .status-light-panel__lamp {
  background: #8ea3bd;
  box-shadow: none;
}

.status-light-panel__name {
  color: #eaf3ff;
  font-size: 13px;
  font-weight: 600;
}

.status-light-panel__desc {
  margin-top: 5px;
  color: rgba(194, 216, 255, 0.7);
  font-size: 12px;
}

.status-light-panel__count {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}

.status-light-panel__count span {
  color: #ffffff;
  font-size: 20px;
  font-weight: 700;
  line-height: 1;
}

.status-light-panel__count em {
  color: rgba(194, 216, 255, 0.76);
  font-size: 12px;
  font-style: normal;
}
</style>
