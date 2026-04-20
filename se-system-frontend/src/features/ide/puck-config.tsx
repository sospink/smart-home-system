import type { Config, Data } from '@puckeditor/core'
import { Button, Progress, Space, Tag, Typography } from 'antd'
import type { ReactNode } from 'react'

import {
  accentMap,
  accentOptions,
  paletteItems,
  type AccentColor,
  type CanvasBlock,
  type EditorComponentType,
} from './workspace-schema'

type SmartHomeBlockProps = {
  title: string
  subtitle: string
  roomName: string
  apiBinding: string
  interactionLabel: string
  accent: AccentColor
}

type SmartHomePuckComponents = {
  DeviceStatCard: SmartHomeBlockProps
  DeviceGridPanel: SmartHomeBlockProps
  SceneActionGroup: SmartHomeBlockProps
  AlertTimeline: SmartHomeBlockProps
  EnvironmentTrendChart: SmartHomeBlockProps
  EnergyGaugePanel: SmartHomeBlockProps
  LightControlPanel: SmartHomeBlockProps
  ClimateControlPanel: SmartHomeBlockProps
  CurtainControlPanel: SmartHomeBlockProps
  SensorStatusCard: SmartHomeBlockProps
  DoorLockCard: SmartHomeBlockProps
  CameraFeedCard: SmartHomeBlockProps
}

type SmartHomePuckComponentName = keyof SmartHomePuckComponents

export type SmartHomePuckData = Data<SmartHomePuckComponents>

const blockTypeMap: Record<EditorComponentType, SmartHomePuckComponentName> = {
  'device-stat': 'DeviceStatCard',
  'device-grid': 'DeviceGridPanel',
  'scene-action': 'SceneActionGroup',
  'alert-list': 'AlertTimeline',
  'environment-chart': 'EnvironmentTrendChart',
  'energy-gauge': 'EnergyGaugePanel',
  'light-control': 'LightControlPanel',
  'climate-control': 'ClimateControlPanel',
  'curtain-control': 'CurtainControlPanel',
  'sensor-status': 'SensorStatusCard',
  'door-lock': 'DoorLockCard',
  'camera-feed': 'CameraFeedCard',
}

const componentTypeMap: Record<SmartHomePuckComponentName, EditorComponentType> = {
  DeviceStatCard: 'device-stat',
  DeviceGridPanel: 'device-grid',
  SceneActionGroup: 'scene-action',
  AlertTimeline: 'alert-list',
  EnvironmentTrendChart: 'environment-chart',
  EnergyGaugePanel: 'energy-gauge',
  LightControlPanel: 'light-control',
  ClimateControlPanel: 'climate-control',
  CurtainControlPanel: 'curtain-control',
  SensorStatusCard: 'sensor-status',
  DoorLockCard: 'door-lock',
  CameraFeedCard: 'camera-feed',
}

function normalizeAccent(value: string | undefined): AccentColor {
  if (value === 'green' || value === 'gold' || value === 'purple') {
    return value
  }

  return 'blue'
}

function renderSmartHomeCard(
  label: string,
  props: SmartHomeBlockProps,
  detail: ReactNode,
) {
  const accent = accentMap[normalizeAccent(props.accent)]

  return (
    <div
      className="puck-smart-card"
      style={{
        borderColor: accent.border,
        background: accent.background,
      }}
    >
      <Space direction="vertical" size={10} style={{ width: '100%' }}>
        <Space size={8} wrap>
          <Tag color={accent.tag}>{label}</Tag>
          <Tag bordered={false}>{props.roomName || '全屋'}</Tag>
        </Space>
        <div>
          <Typography.Title level={5} style={{ margin: 0 }}>
            {props.title}
          </Typography.Title>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {props.subtitle}
          </Typography.Paragraph>
        </div>
        {detail}
        <Space className="puck-smart-card__footer" size={8} wrap>
          <Typography.Text code>{props.apiBinding}</Typography.Text>
          <Button type="primary" size="small">
            {props.interactionLabel}
          </Button>
        </Space>
      </Space>
    </div>
  )
}

function buildPuckBlockProps(block: CanvasBlock): SmartHomeBlockProps {
  return {
    title: block.title,
    subtitle: block.subtitle,
    roomName: block.roomName,
    apiBinding: block.apiBinding,
    interactionLabel: block.interactionLabel,
    accent: block.accent,
  }
}

function createSharedFields() {
  return {
    title: { type: 'text' as const, label: '标题' },
    subtitle: { type: 'text' as const, label: '说明' },
    roomName: { type: 'text' as const, label: '房间' },
    apiBinding: { type: 'text' as const, label: 'API 绑定' },
    interactionLabel: { type: 'text' as const, label: '按钮文案' },
    accent: { type: 'select' as const, label: '主题色', options: accentOptions },
  }
}

export const puckConfig: Config<SmartHomePuckComponents> = {
  components: {
    DeviceStatCard: {
      label: '设备统计卡',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '统计卡',
          props,
          <div className="puck-smart-card__metric-row">
            <div className="puck-smart-card__metric">
              <Typography.Text type="secondary">在线设备</Typography.Text>
              <Typography.Title level={3} style={{ margin: 0 }}>
                12
              </Typography.Title>
            </div>
            <div className="puck-smart-card__metric">
              <Typography.Text type="secondary">告警数量</Typography.Text>
              <Typography.Title level={3} style={{ margin: 0 }}>
                3
              </Typography.Title>
            </div>
          </div>,
        ),
    },
    DeviceGridPanel: {
      label: '设备网格',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '设备网格',
          props,
          <div className="puck-smart-card__chip-list">
            <Tag color="success">客厅主灯</Tag>
            <Tag color="processing">窗帘电机</Tag>
            <Tag color="warning">新风系统</Tag>
          </div>,
        ),
    },
    SceneActionGroup: {
      label: '场景动作按钮组',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '场景联动',
          props,
          <Space size={8} wrap>
            <Button size="small">回家模式</Button>
            <Button size="small">离家模式</Button>
            <Button size="small">睡眠模式</Button>
          </Space>,
        ),
    },
    AlertTimeline: {
      label: '告警时间线',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '告警列表',
          props,
          <Space direction="vertical" size={6} style={{ width: '100%' }}>
            <Typography.Text>18:32 客厅门磁离线</Typography.Text>
            <Typography.Text>18:20 烟感告警已确认</Typography.Text>
            <Typography.Text>18:05 温湿度传感器恢复正常</Typography.Text>
          </Space>,
        ),
    },
    EnvironmentTrendChart: {
      label: '环境趋势图',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '环境趋势',
          props,
          <div className="puck-smart-card__chart-line">
            <div />
          </div>,
        ),
    },
    EnergyGaugePanel: {
      label: '能耗仪表盘',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '能耗仪表',
          props,
          <Progress percent={68} strokeColor="#1677ff" trailColor="rgba(15, 23, 42, 0.08)" />,
        ),
    },
    LightControlPanel: {
      label: '灯光控制面板',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '灯光控制',
          props,
          <Space size={8} wrap>
            <Tag color="gold">亮度 82%</Tag>
            <Tag color="processing">色温 4200K</Tag>
            <Tag color="success">回家模式</Tag>
          </Space>,
        ),
    },
    ClimateControlPanel: {
      label: '空调温控面板',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '空调温控',
          props,
          <div className="puck-smart-card__metric-row">
            <div className="puck-smart-card__metric">
              <Typography.Text type="secondary">当前温度</Typography.Text>
              <Typography.Title level={3} style={{ margin: 0 }}>
                24℃
              </Typography.Title>
            </div>
            <div className="puck-smart-card__metric">
              <Typography.Text type="secondary">运行模式</Typography.Text>
              <Typography.Title level={5} style={{ margin: 0 }}>
                制冷 / 自动风
              </Typography.Title>
            </div>
          </div>,
        ),
    },
    CurtainControlPanel: {
      label: '窗帘控制面板',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '窗帘控制',
          props,
          <Space size={8} wrap>
            <Button size="small">全开</Button>
            <Button size="small">50%</Button>
            <Button size="small">全关</Button>
          </Space>,
        ),
    },
    SensorStatusCard: {
      label: '传感器状态卡',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '传感器状态',
          props,
          <Space direction="vertical" size={6} style={{ width: '100%' }}>
            <Typography.Text>温度：23.4℃</Typography.Text>
            <Typography.Text>湿度：52%</Typography.Text>
            <Typography.Text>烟雾：正常</Typography.Text>
          </Space>,
        ),
    },
    DoorLockCard: {
      label: '门锁状态卡',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '门锁状态',
          props,
          <Space size={8} wrap>
            <Tag color="success">门锁已上锁</Tag>
            <Tag color="processing">电量 78%</Tag>
          </Space>,
        ),
    },
    CameraFeedCard: {
      label: '摄像头监看卡',
      fields: createSharedFields(),
      render: (props) =>
        renderSmartHomeCard(
          '摄像头监看',
          props,
          <div className="puck-smart-card__camera-frame">
            <Typography.Text>实时视频流预览占位</Typography.Text>
          </div>,
        ),
    },
  },
}

export function convertBlocksToPuckData(blocks: CanvasBlock[]): SmartHomePuckData {
  return {
    root: {},
    content: blocks.map((block) => ({
      type: blockTypeMap[block.type],
      props: {
        id: block.id,
        ...buildPuckBlockProps(block),
      },
    })),
  }
}

export function convertPuckDataToBlocks(data: Partial<SmartHomePuckData>): CanvasBlock[] {
  return (data.content ?? []).map((item) => {
    const type = componentTypeMap[item.type as SmartHomePuckComponentName]
    const paletteItem = paletteItems.find((entry) => entry.type === type) ?? paletteItems[0]
    const props = item.props as Partial<SmartHomeBlockProps> & { id?: string }

    return {
      id: props.id ?? `${type}-${Math.random().toString(36).slice(2, 8)}`,
      type,
      name: paletteItem.name,
      title: props.title ?? paletteItem.name,
      subtitle: props.subtitle ?? paletteItem.summary,
      accent: normalizeAccent(props.accent),
      apiBinding: props.apiBinding ?? paletteItem.defaultApiBinding,
      roomName: props.roomName ?? paletteItem.defaultRoomName,
      interactionLabel: props.interactionLabel ?? paletteItem.defaultInteractionLabel,
    }
  })
}
