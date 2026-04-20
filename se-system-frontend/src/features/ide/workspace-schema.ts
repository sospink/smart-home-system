export type EditorComponentType =
  | 'device-stat'
  | 'scene-action'
  | 'alert-list'
  | 'environment-chart'
  | 'device-grid'
  | 'energy-gauge'
  | 'light-control'
  | 'climate-control'
  | 'curtain-control'
  | 'sensor-status'
  | 'door-lock'
  | 'camera-feed'

export type WorkspaceLanguage = 'html' | 'css' | 'javascript' | 'vue'

export type AccentColor = 'blue' | 'green' | 'gold' | 'purple'

export interface PaletteItem {
  type: EditorComponentType
  name: string
  summary: string
  category: '数据展示' | '设备控制' | '告警联动' | '智能家居专用'
  defaultApiBinding: string
  defaultRoomName: string
  defaultInteractionLabel: string
}

export interface CanvasBlock {
  id: string
  type: EditorComponentType
  name: string
  title: string
  subtitle: string
  accent: AccentColor
  apiBinding: string
  roomName: string
  interactionLabel: string
}

export const paletteItems: PaletteItem[] = [
  {
    type: 'device-stat',
    name: '设备统计卡',
    summary: '展示在线数、离线数和告警总数。',
    category: '数据展示',
    defaultApiBinding: '/api/v1/devices/summary',
    defaultRoomName: '全屋',
    defaultInteractionLabel: '查看设备总览',
  },
  {
    type: 'device-grid',
    name: '设备网格',
    summary: '展示房间设备卡片和状态概览。',
    category: '设备控制',
    defaultApiBinding: '/api/v1/devices',
    defaultRoomName: '客厅',
    defaultInteractionLabel: '批量控制设备',
  },
  {
    type: 'scene-action',
    name: '场景动作按钮组',
    summary: '用于回家、离家、睡眠等模式切换。',
    category: '设备控制',
    defaultApiBinding: '/api/v1/scenes/execute',
    defaultRoomName: '全屋',
    defaultInteractionLabel: '执行场景联动',
  },
  {
    type: 'alert-list',
    name: '告警时间线',
    summary: '展示最近告警、确认状态和处理人。',
    category: '告警联动',
    defaultApiBinding: '/api/v1/alerts',
    defaultRoomName: '安防中心',
    defaultInteractionLabel: '确认告警',
  },
  {
    type: 'environment-chart',
    name: '环境趋势图',
    summary: '展示温湿度、PM2.5 等实时趋势。',
    category: '数据展示',
    defaultApiBinding: '/api/v1/metrics/environment',
    defaultRoomName: '卧室',
    defaultInteractionLabel: '查看趋势详情',
  },
  {
    type: 'energy-gauge',
    name: '能耗仪表盘',
    summary: '展示家庭总能耗和峰值负载状态。',
    category: '数据展示',
    defaultApiBinding: '/api/v1/metrics/energy',
    defaultRoomName: '能源中心',
    defaultInteractionLabel: '打开能耗分析',
  },
  {
    type: 'light-control',
    name: '灯光控制面板',
    summary: '用于灯光开关、亮度、色温和场景模式联动。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/devices/lights/control',
    defaultRoomName: '客厅',
    defaultInteractionLabel: '执行灯光联动',
  },
  {
    type: 'climate-control',
    name: '空调温控面板',
    summary: '用于模式切换、目标温度、风速和睡眠模式控制。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/devices/hvac/control',
    defaultRoomName: '主卧',
    defaultInteractionLabel: '同步温控策略',
  },
  {
    type: 'curtain-control',
    name: '窗帘控制面板',
    summary: '用于开合度控制、预设位置和日照联动策略。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/devices/curtains/control',
    defaultRoomName: '阳台',
    defaultInteractionLabel: '执行窗帘动作',
  },
  {
    type: 'sensor-status',
    name: '传感器状态卡',
    summary: '用于温湿度、烟雾、人体和门磁等传感器状态展示。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/sensors',
    defaultRoomName: '安防中心',
    defaultInteractionLabel: '查看传感器详情',
  },
  {
    type: 'door-lock',
    name: '门锁状态卡',
    summary: '用于门锁状态、电量和远程开锁授权控制。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/devices/locks/control',
    defaultRoomName: '入户门',
    defaultInteractionLabel: '远程开锁',
  },
  {
    type: 'camera-feed',
    name: '摄像头监看卡',
    summary: '用于展示摄像头在线状态、事件回放和告警快照。',
    category: '智能家居专用',
    defaultApiBinding: '/api/v1/devices/cameras/stream',
    defaultRoomName: '玄关',
    defaultInteractionLabel: '查看实时画面',
  },
]

export const accentMap = {
  blue: {
    tag: 'blue',
    border: 'rgba(22, 119, 255, 0.2)',
    background: 'rgba(22, 119, 255, 0.08)',
  },
  green: {
    tag: 'green',
    border: 'rgba(82, 196, 26, 0.2)',
    background: 'rgba(82, 196, 26, 0.08)',
  },
  gold: {
    tag: 'gold',
    border: 'rgba(250, 173, 20, 0.24)',
    background: 'rgba(250, 173, 20, 0.1)',
  },
  purple: {
    tag: 'purple',
    border: 'rgba(114, 46, 209, 0.22)',
    background: 'rgba(114, 46, 209, 0.08)',
  },
} as const

export const accentOptions = [
  { label: '蓝色', value: 'blue' },
  { label: '绿色', value: 'green' },
  { label: '金色', value: 'gold' },
  { label: '紫色', value: 'purple' },
]

export const workspaceLanguageOptions = [
  { label: 'HTML', value: 'html' },
  { label: 'CSS', value: 'css' },
  { label: 'JavaScript', value: 'javascript' },
  { label: 'Vue.js', value: 'vue' },
]

export const defaultCodeMap: Record<WorkspaceLanguage, string> = {
  html: `<section class="device-dashboard">
  <header class="device-dashboard__header">
    <h1>全屋设备总览</h1>
    <p>展示设备状态、环境趋势与告警信息</p>
  </header>
  <main class="device-dashboard__grid">
    <article class="metric-card">在线设备 12 台</article>
    <article class="metric-card">离线设备 2 台</article>
    <article class="metric-card">当前告警 1 条</article>
  </main>
</section>`,
  css: `.device-dashboard {
  padding: 24px;
  background: linear-gradient(180deg, #f8fbff 0%, #eef4ff 100%);
}

.device-dashboard__header h1 {
  margin: 0 0 8px;
  color: #0f172a;
}

.device-dashboard__grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-top: 20px;
}

.metric-card {
  padding: 20px;
  border-radius: 16px;
  background: #ffffff;
  border: 1px solid rgba(22, 119, 255, 0.12);
}`,
  javascript: `export function createDashboardState() {
  return {
    title: '全屋设备总览',
    refreshInterval: 3000,
    widgets: ['device-stat', 'environment-chart', 'alert-list'],
  }
}

export function handleSceneExecute(sceneCode) {
  console.log('执行场景：', sceneCode)
}`,
  vue: `<template>
  <section class="dashboard-page">
    <h1>{{ title }}</h1>
    <p>当前在线设备：{{ onlineCount }} 台</p>
  </section>
</template>

<script setup>
import { ref } from 'vue'

const title = ref('全屋智能工作台')
const onlineCount = ref(12)
</script>

<style scoped>
.dashboard-page {
  padding: 24px;
  color: #0f172a;
}
</style>`,
}

export function buildBlock(type: EditorComponentType): CanvasBlock {
  const source = paletteItems.find((item) => item.type === type) ?? paletteItems[0]

  return {
    id: `${type}-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    type,
    name: source.name,
    title: source.name,
    subtitle: source.summary,
    accent: 'blue',
    apiBinding: source.defaultApiBinding,
    roomName: source.defaultRoomName,
    interactionLabel: source.defaultInteractionLabel,
  }
}
