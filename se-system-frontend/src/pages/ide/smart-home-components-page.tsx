import {
  CameraOutlined,
  ControlOutlined,
  EyeOutlined,
  LockOutlined,
  PlusOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  Alert,
  App,
  Button,
  Descriptions,
  Drawer,
  Empty,
  List,
  Progress,
  Segmented,
  Select,
  Slider,
  Space,
  Statistic,
  Switch,
  Tag,
  Typography,
} from 'antd'
import type { ReactNode } from 'react'
import { useMemo, useState, useSyncExternalStore } from 'react'
import { useNavigate } from 'react-router-dom'

import { StandardFilterCard } from '../../components/common/standard-filter-card'
import {
  paletteItems,
  type EditorComponentType,
  type PaletteItem,
} from '../../features/ide/component-palette'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { getAmisProjectPage, saveAmisProjectPage } from '../../services/amis'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
import { useActiveProjectStore } from '../../stores/active-project-store'
import { useAuthStore } from '../../stores/auth-store'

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

const amisTypeMap: Partial<Record<EditorComponentType, string>> = {
  'light-control': 'smart-light-control',
  'climate-control': 'smart-climate-control',
  'curtain-control': 'smart-curtain-control',
  'sensor-status': 'smart-sensor-status',
  'door-lock': 'smart-door-lock',
  'camera-feed': 'smart-camera-feed',
}

const runtimeDataSource = '/api/amis/runtime/dashboard'

const runtimeBindingMap: Partial<Record<EditorComponentType, Record<string, unknown>>> = {
  'light-control': {
    value: '${runtime.real_controllable_count}',
    unit: '台',
    trend: '${runtime.real_entity_trend}',
  },
  'climate-control': {
    status: '待绑定兼容设备',
    trend: '${runtime.sync_text}',
  },
  'curtain-control': {
    status: '待绑定兼容设备',
    trend: '${runtime.sync_text}',
  },
  'sensor-status': {
    value: '${runtime.real_readonly_count}',
    unit: '条',
    trend: '${runtime.real_entity_trend}',
  },
  'door-lock': {
    status: '待绑定兼容设备',
    trend: '${runtime.sync_text}',
  },
  'camera-feed': {
    status: '待绑定兼容设备',
    trend: '${runtime.sync_text}',
  },
}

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
    status: '可配置',
  },
  'climate-control': {
    scene: '环境调节',
    capability: ['模式', '温度', '风速'],
    icon: <ControlOutlined />,
    status: '可配置',
  },
  'curtain-control': {
    scene: '窗帘联动',
    capability: ['开合度', '预设位', '日照联动'],
    icon: <ControlOutlined />,
    status: '可配置',
  },
  'sensor-status': {
    scene: '环境监测',
    capability: ['温湿度', '烟雾', '人体感应'],
    icon: <ControlOutlined />,
    status: '可配置',
  },
  'door-lock': {
    scene: '安防监控',
    capability: ['锁状态', '远程开锁', '电量'],
    icon: <LockOutlined />,
    status: '可配置',
  },
  'camera-feed': {
    scene: '安防监控',
    capability: ['直播流', '事件回放', '快照'],
    icon: <CameraOutlined />,
    status: '可配置',
  },
}

function resolvePreviewMeta(item: PaletteItem): SmartHomePreviewMeta {
  return previewMetaMap[item.type]
}

function buildAmisComponentNode(item: PaletteItem) {
  const componentType = amisTypeMap[item.type]
  if (!componentType) {
    throw new Error('当前组件暂未映射到低代码物料')
  }

  return {
    type: componentType,
    id: `${componentType}-${Date.now()}`,
    title: item.name,
    roomName: item.defaultRoomName,
    status: '待绑定兼容设备',
    apiBinding: runtimeDataSource,
    interactionLabel: item.defaultInteractionLabel,
    ...(runtimeBindingMap[item.type] ?? {}),
  }
}

function isSchemaRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value && typeof value === 'object' && !Array.isArray(value))
}

function isRuntimeService(node: Record<string, unknown>) {
  if (node.type !== 'service') {
    return false
  }
  if (node.name === 'smart-home-runtime-service') {
    return true
  }

  const api = node.api
  if (typeof api === 'string') {
    return api === runtimeDataSource
  }
  return isSchemaRecord(api) && api.url === runtimeDataSource
}

function findRuntimeServiceBody(node: unknown): unknown[] | null {
  if (Array.isArray(node)) {
    for (const item of node) {
      const body = findRuntimeServiceBody(item)
      if (body) {
        return body
      }
    }
    return null
  }
  if (!isSchemaRecord(node)) {
    return null
  }
  if (isRuntimeService(node) && Array.isArray(node.body)) {
    return node.body
  }

  for (const value of Object.values(node)) {
    const body = findRuntimeServiceBody(value)
    if (body) {
      return body
    }
  }
  return null
}

function appendComponentToSchema(schemaJSON: string, item: PaletteItem) {
  let schema: unknown
  try {
    schema = JSON.parse(schemaJSON)
  } catch {
    throw new Error('当前项目页面结构不是合法 JSON，无法加入组件')
  }

  if (!schema || typeof schema !== 'object' || Array.isArray(schema)) {
    throw new Error('当前项目页面结构不支持加入组件')
  }

  const page = schema as Record<string, unknown>
  const component = buildAmisComponentNode(item)
  const runtimeServiceBody = findRuntimeServiceBody(page)
  if (runtimeServiceBody) {
    runtimeServiceBody.push(component)
  } else if (Array.isArray(page.body)) {
    page.body.push(component)
  } else if (page.body == null) {
    page.body = [component]
  } else {
    page.body = [page.body, component]
  }

  return JSON.stringify(page, null, 2)
}

function SmartHomeComponentPreview({ item }: { item: PaletteItem }) {
  const [enabled, setEnabled] = useState(false)
  const [brightness, setBrightness] = useState(50)
  const [temperature, setTemperature] = useState(24)
  const [curtainPosition, setCurtainPosition] = useState(50)
  const [climateMode, setClimateMode] = useState('制冷')
  const [cameraMode, setCameraMode] = useState('实时画面')

  if (item.type === 'light-control') {
    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>灯光设备</Typography.Title>
            <Typography.Text type="secondary">未选择设备</Typography.Text>
          </div>
          <Switch checked={enabled} checkedChildren="开启" unCheckedChildren="关闭" onChange={setEnabled} />
        </div>
        <div className="smart-home-component-preview__control">
          <Typography.Text strong>预设亮度</Typography.Text>
          <Typography.Text type="secondary">{enabled ? `${brightness}%` : '已关闭'}</Typography.Text>
          <Slider disabled={!enabled} value={brightness} onChange={setBrightness} />
        </div>
        <Segmented block options={['暖光', '自然光', '冷光']} defaultValue="自然光" disabled={!enabled} />
      </div>
    )
  }

  if (item.type === 'climate-control') {
    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>空调设备</Typography.Title>
            <Typography.Text type="secondary">未选择设备</Typography.Text>
          </div>
          <Switch checked={enabled} checkedChildren="运行" unCheckedChildren="关闭" onChange={setEnabled} />
        </div>
        <Statistic title="目标温度预设" value={temperature} suffix="°C" />
        <Slider disabled={!enabled} min={16} max={30} value={temperature} onChange={setTemperature} />
        <Segmented
          block
          disabled={!enabled}
          value={climateMode}
          options={['制冷', '除湿', '送风']}
          onChange={(value) => setClimateMode(String(value))}
        />
      </div>
    )
  }

  if (item.type === 'curtain-control') {
    const curtainPreset = curtainPosition === 100 ? '全开' : curtainPosition === 50 ? '半开' : curtainPosition === 0 ? '全关' : undefined

    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>窗帘设备</Typography.Title>
            <Typography.Text type="secondary">未选择设备</Typography.Text>
          </div>
          <Progress type="circle" size={76} percent={curtainPosition} />
        </div>
        <div className="smart-home-component-preview__control">
          <Typography.Text strong>预设开合度</Typography.Text>
          <Typography.Text type="secondary">{curtainPosition}%</Typography.Text>
          <Slider value={curtainPosition} onChange={setCurtainPosition} />
        </div>
        <Segmented
          block
          options={['全开', '半开', '全关']}
          value={curtainPreset}
          onChange={(value) => {
            const positionMap: Record<string, number> = { 全开: 100, 半开: 50, 全关: 0 }
            setCurtainPosition(positionMap[String(value)] ?? 50)
          }}
        />
      </div>
    )
  }

  if (item.type === 'sensor-status') {
    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>传感器设备</Typography.Title>
            <Typography.Text type="secondary">绑定后显示采集数据</Typography.Text>
          </div>
          <Tag>待绑定</Tag>
        </div>
        <div className="smart-home-component-preview__metrics">
          <Statistic title="温度" value="--" />
          <Statistic title="湿度" value="--" />
          <Statistic title="PM2.5" value="--" />
          <Statistic title="人体感应" value="--" />
        </div>
      </div>
    )
  }

  if (item.type === 'door-lock') {
    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>门锁设备</Typography.Title>
            <Typography.Text type="secondary">绑定后显示门锁状态</Typography.Text>
          </div>
          <Tag>待绑定</Tag>
        </div>
        <div className="smart-home-component-preview__metrics smart-home-component-preview__metrics--two">
          <Statistic title="门锁电量" value="--" />
          <Statistic title="今日开锁" value="--" />
        </div>
        <Button disabled>选择设备后可用</Button>
      </div>
    )
  }

  if (item.type === 'camera-feed') {
    return (
      <div className="smart-home-component-preview">
        <div className="smart-home-component-preview__headline">
          <div>
            <Typography.Title level={4}>摄像头设备</Typography.Title>
            <Typography.Text type="secondary">绑定后显示设备画面</Typography.Text>
          </div>
          <Tag>待绑定</Tag>
        </div>
        <div className="smart-home-component-preview__camera">
          <CameraOutlined />
          <Typography.Text>{cameraMode}</Typography.Text>
          <Typography.Text type="secondary">设备画面区域</Typography.Text>
        </div>
        <Segmented
          block
          value={cameraMode}
          options={['实时画面', '事件回放', '告警快照']}
          onChange={(value) => setCameraMode(String(value))}
        />
      </div>
    )
  }

  return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前组件暂无预览" />
}

// 合同第27条：需提供灯光、空调、窗帘、传感器等智能家居专用组件，并可进入低代码编辑器继续配置。
export function SmartHomeComponentsPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId)
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId)
  const [filters, setFilters] = useState<SmartHomeFilters>({})
  const [previewItem, setPreviewItem] = useState<PaletteItem | null>(null)
  const [addingItemType, setAddingItemType] = useState<EditorComponentType | null>(null)
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable

  const projectsQuery = useQuery({
    queryKey: getProjectOptionsQueryKey(tenantCode),
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
    enabled: platformReachable,
    staleTime: projectOptionsStaleTime,
  })
  const projects = platformReachable && !projectsQuery.isError ? projectsQuery.data?.items ?? [] : []
  const writableProjects = projects.filter((project) => project.status !== 'archived')
  const selectedProject = writableProjects.find((project) => project.id === activeProjectId) ?? null
  const effectiveProjectId = selectedProject?.id ?? writableProjects[0]?.id ?? 0
  const effectiveProject = selectedProject ?? writableProjects[0] ?? null
  const canAddComponent = platformReachable && Boolean(effectiveProjectId) && !projectsQuery.isLoading && !projectsQuery.isError
  const editorPath = effectiveProjectId ? `/ide/editor?projectId=${effectiveProjectId}` : '/ide/editor'

  const addComponentMutation = useMutation({
    mutationFn: async (item: PaletteItem) => {
      if (!platformReachable) {
        throw new Error('平台服务暂不可达，当前无法加入低代码项目')
      }
      if (!effectiveProjectId) {
        throw new Error('请先创建或选择一个低代码项目')
      }

      const page = await getAmisProjectPage(effectiveProjectId)
      const schemaJSON = appendComponentToSchema(page.schema_json, item)
      return saveAmisProjectPage(effectiveProjectId, schemaJSON)
    },
    onSuccess: (_, item) => {
      message.success(`${item.name}已加入“${effectiveProject?.name ?? '当前低代码项目'}”`)
      setPreviewItem(null)
      setActiveProjectId(effectiveProjectId)
      void queryClient.invalidateQueries({ queryKey: ['amis-project-page', effectiveProjectId] })
      navigate(editorPath)
    },
    onError: (error) => {
      if (!effectiveProjectId) {
        message.warning('当前还没有可绑定的项目，请先新建应用项目')
        navigate('/ide/projects/new')
        return
      }

      message.error(getRequestErrorDescription(error, '加入低代码项目失败'))
    },
    onSettled: () => setAddingItemType(null),
  })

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
        <StatisticCard statistic={{ title: '支持预览', value: smartHomeItems.length, suffix: '种' }} />
        <StatisticCard statistic={{ title: '组件覆盖', value: '6类', description: '灯光 / 空调 / 窗帘 / 传感器 / 门锁 / 摄像头' }} />
      </div>

      <ProCard
        title="低代码项目目标"
        extra={effectiveProject ? (
          <Button onClick={() => navigate(editorPath)}>进入当前项目</Button>
        ) : null}
      >
        {projectsQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="低代码项目读取失败"
            description={getRequestErrorDescription(projectsQuery.error, '请检查网络后重试')}
            action={<Button size="small" onClick={() => void projectsQuery.refetch()}>重试</Button>}
          />
        ) : !platformReachable ? (
          <Alert
            showIcon
            type="warning"
            message="平台服务暂不可达"
            description="项目目标和加入操作已暂停，组件设计预览仍可正常查看。"
          />
        ) : projectsQuery.isLoading ? (
          <Select loading disabled placeholder="正在读取低代码项目" style={{ width: 360, maxWidth: '100%' }} />
        ) : effectiveProject ? (
          <Space size={12} wrap>
            <Typography.Text type="secondary">组件加入目标</Typography.Text>
            <Select
              showSearch
              optionFilterProp="label"
              value={effectiveProjectId}
              options={projects.map((project) => ({
                label: `${project.name}（${project.project_code}）`,
                value: project.id,
                disabled: project.status === 'archived',
              }))}
              style={{ width: 360, maxWidth: '100%' }}
              disabled={!platformReachable}
              onChange={setActiveProjectId}
            />
            <Tag color={effectiveProject.status === 'published' ? 'success' : 'processing'}>
              {effectiveProject.status === 'published' ? '已发布' : effectiveProject.status === 'archived' ? '已归档' : '草稿'}
            </Tag>
            <Typography.Text type="secondary">加入组件时将写入此项目的当前低代码页面</Typography.Text>
          </Space>
        ) : (
          <Alert
            showIcon
            type="info"
            message={projects.length > 0 ? '当前工作空间暂无可编辑的低代码项目' : '当前工作空间暂无低代码项目'}
            action={<Button type="primary" size="small" onClick={() => navigate('/ide/projects/new')}>新建项目</Button>}
          />
        )}
      </ProCard>

      <StandardFilterCard
        title="组件筛选"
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
      </StandardFilterCard>

      <List
        grid={{ gutter: 16, column: 3 }}
        dataSource={filteredItems}
        rowKey="type"
        locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前筛选条件下无匹配组件" /> }}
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
                  <Space size={10} wrap>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      disabled={!canAddComponent}
                      loading={addComponentMutation.isPending && addingItemType === item.type}
                      onClick={() => {
                        setAddingItemType(item.type)
                        addComponentMutation.mutate(item)
                      }}
                    >
                      加入低代码项目
                    </Button>
                    <Button icon={<EyeOutlined />} onClick={() => setPreviewItem(item)}>组件预览</Button>
                  </Space>
                </Space>
              </ProCard>
            </List.Item>
          )
        }}
      />

      <Drawer
        open={Boolean(previewItem)}
        width={680}
        title={previewItem ? `${previewItem.name}设计预览` : '组件设计预览'}
        onClose={() => setPreviewItem(null)}
        extra={previewItem ? (
          <Button
            type="primary"
            icon={<PlusOutlined />}
            disabled={!canAddComponent}
            loading={addComponentMutation.isPending}
            onClick={() => {
              setAddingItemType(previewItem.type)
              addComponentMutation.mutate(previewItem)
            }}
          >
            加入低代码项目
          </Button>
        ) : null}
      >
        {previewItem ? (
          <Space direction="vertical" size={20} style={{ width: '100%' }}>
            <Descriptions
              size="small"
              column={2}
              items={[
                { key: 'scene', label: '适用场景', children: resolvePreviewMeta(previewItem).scene },
                { key: 'room', label: '默认空间', children: previewItem.defaultRoomName },
                { key: 'preview', label: '预览状态', children: <Tag color="gold">未绑定现场设备</Tag> },
                {
                  key: 'capability',
                  label: '组件能力',
                  children: (
                    <Space wrap>
                      {resolvePreviewMeta(previewItem).capability.map((capability) => <Tag key={capability}>{capability}</Tag>)}
                    </Space>
                  ),
                },
              ]}
            />
            <ProCard title="交互预览" headerBordered>
              <SmartHomeComponentPreview key={previewItem.type} item={previewItem} />
            </ProCard>
          </Space>
        ) : null}
      </Drawer>
    </Space>
  )
}
