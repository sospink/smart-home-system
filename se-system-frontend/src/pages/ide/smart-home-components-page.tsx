import {
  CameraOutlined,
  ControlOutlined,
  LockOutlined,
  PlusOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { Button, List, Space, Tag, Typography, message } from 'antd'
import type { ReactNode } from 'react'
import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import {
  paletteItems,
  type EditorComponentType,
  type PaletteItem,
} from '../../features/ide/workspace-schema'
import { useEditorWorkspaceStore } from '../../stores/editor-workspace-store'

interface SmartHomePreviewMeta {
  scene: string
  capability: string[]
  icon: ReactNode
  status: string
}

interface SmartHomeFilters {
  keyword?: string
  room?: string
}

const smartHomeItems = paletteItems.filter((item) => item.category === '智能家居专用')

const roomOptions = ['客厅', '主卧', '阳台', '安防中心', '入户门', '玄关']

const previewMetaMap: Record<EditorComponentType, SmartHomePreviewMeta> = {
  'device-stat': {
    scene: '全屋概览',
    capability: ['在线数', '告警数'],
    icon: <ThunderboltOutlined />,
    status: '系统级组件',
  },
  'scene-action': {
    scene: '全屋概览',
    capability: ['场景联动', '快捷执行'],
    icon: <ControlOutlined />,
    status: '系统级组件',
  },
  'alert-list': {
    scene: '安防中心',
    capability: ['告警流转', '事件确认'],
    icon: <LockOutlined />,
    status: '系统级组件',
  },
  'environment-chart': {
    scene: '环境监测',
    capability: ['温湿度', '趋势变化'],
    icon: <ControlOutlined />,
    status: '系统级组件',
  },
  'device-grid': {
    scene: '房间设备',
    capability: ['批量控制', '快速切换'],
    icon: <ControlOutlined />,
    status: '系统级组件',
  },
  'energy-gauge': {
    scene: '能源中心',
    capability: ['能耗监测', '峰值负载'],
    icon: <ThunderboltOutlined />,
    status: '系统级组件',
  },
  'light-control': {
    scene: '智能照明',
    capability: ['开关', '亮度', '色温'],
    icon: <ThunderboltOutlined />,
    status: '已注册到 Puck',
  },
  'climate-control': {
    scene: '环境调节',
    capability: ['模式', '温度', '风速'],
    icon: <ControlOutlined />,
    status: '已注册到 Puck',
  },
  'curtain-control': {
    scene: '窗帘联动',
    capability: ['开合度', '预设位', '日照联动'],
    icon: <ControlOutlined />,
    status: '已注册到 Puck',
  },
  'sensor-status': {
    scene: '环境监测',
    capability: ['温湿度', '烟雾', '人体感应'],
    icon: <ControlOutlined />,
    status: '已注册到 Puck',
  },
  'door-lock': {
    scene: '安防监控',
    capability: ['锁状态', '远程开锁', '电量'],
    icon: <LockOutlined />,
    status: '已注册到 Puck',
  },
  'camera-feed': {
    scene: '安防监控',
    capability: ['直播流', '事件回放', '快照'],
    icon: <CameraOutlined />,
    status: '已注册到 Puck',
  },
}

function resolvePreviewMeta(item: PaletteItem): SmartHomePreviewMeta {
  return previewMetaMap[item.type]
}

// 合同第27条：需提供灯光、空调、窗帘、传感器等智能家居专用组件，并可进入低代码工作台继续配置。
export function SmartHomeComponentsPage() {
  const navigate = useNavigate()
  const addBlock = useEditorWorkspaceStore((state) => state.addBlock)
  const selectBlock = useEditorWorkspaceStore((state) => state.selectBlock)
  const [filters, setFilters] = useState<SmartHomeFilters>({})

  const filteredItems = useMemo(() => {
    return smartHomeItems.filter((item) => {
      const keyword = filters.keyword?.trim().toLowerCase() ?? ''
      const room = filters.room?.trim() ?? ''
      const matchesKeyword =
        !keyword ||
        item.name.toLowerCase().includes(keyword) ||
        item.summary.toLowerCase().includes(keyword)
      const matchesRoom = !room || item.defaultRoomName === room

      return matchesKeyword && matchesRoom
    })
  }, [filters])

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '专用组件数', value: smartHomeItems.length, suffix: '种' }} />
        <StatisticCard statistic={{ title: '当前可见', value: filteredItems.length, suffix: '种' }} />
        <StatisticCard statistic={{ title: 'Puck 注册状态', value: '已接入', description: '组件可直接加入低代码画布' }} />
        <StatisticCard statistic={{ title: '组件覆盖', value: '6类', description: '灯光 / 空调 / 窗帘 / 传感器 / 门锁 / 摄像头' }} />
      </div>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{
            searchConfig: {
              submitText: '应用筛选',
              resetText: '重置条件',
            },
          }}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword,
              room: values.room,
            })
            return true
          }}
        >
          <ProFormText name="keyword" label="关键字" placeholder="组件名称 / 用途 / 场景" />
          <ProFormSelect
            name="room"
            label="默认空间"
            options={roomOptions.map((item) => ({ label: item, value: item }))}
          />
        </QueryFilter>
      </ProCard>

      <List
        grid={{ gutter: 16, column: 3 }}
        dataSource={filteredItems}
        renderItem={(item) => {
          const previewMeta = resolvePreviewMeta(item)

          return (
            <List.Item>
              <ProCard
                title={item.name}
                extra={<Tag color="processing">{previewMeta.status}</Tag>}
                headerBordered
                bodyStyle={{ minHeight: 232 }}
              >
                <Space direction="vertical" size={14} style={{ width: '100%' }}>
                  <div className="smart-home-component-card__hero">
                    <span className="smart-home-component-card__icon">{previewMeta.icon}</span>
                    <div>
                      <Typography.Text strong>{previewMeta.scene}</Typography.Text>
                      <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                        {item.summary}
                      </Typography.Paragraph>
                    </div>
                  </div>
                  <Space wrap>
                    {previewMeta.capability.map((tag) => (
                      <Tag key={tag}>{tag}</Tag>
                    ))}
                    <Tag color="blue">{item.defaultRoomName}</Tag>
                  </Space>
                  <Typography.Text code>{item.defaultApiBinding}</Typography.Text>
                  <Space size={10} wrap>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => {
                        const block = addBlock(item.type)
                        selectBlock(block.id)
                        message.success(`已将“${item.name}”加入当前工作台`)
                      }}
                    >
                      加入当前工作台
                    </Button>
                    <Button onClick={() => navigate('/ide/editor')}>前往 Puck 编辑器</Button>
                  </Space>
                </Space>
              </ProCard>
            </List.Item>
          )
        }}
      />
    </Space>
  )
}
