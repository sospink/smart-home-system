import {
  AppstoreAddOutlined,
  EyeOutlined,
  RightOutlined,
  SearchOutlined,
} from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import {
  Alert,
  AutoComplete,
  Avatar,
  Badge,
  Button,
  Card,
  Cascader,
  Checkbox,
  Collapse,
  DatePicker,
  Descriptions,
  Drawer,
  Empty,
  Input,
  InputNumber,
  List,
  Progress,
  Radio,
  Rate,
  Result,
  Segmented,
  Select,
  Slider,
  Space,
  Statistic,
  Steps,
  Switch,
  Table,
  Tabs,
  Tag,
  TimePicker,
  Timeline,
  TreeSelect,
  Typography,
  message,
} from 'antd'
import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import {
  paletteItems,
  type EditorComponentType,
} from '../../features/ide/workspace-schema'
import { useEditorWorkspaceStore } from '../../stores/editor-workspace-store'

type UIShowcaseCategory = '基础交互' | '表单录入' | '数据展示' | '反馈提示' | '导航布局'

type UIShowcasePreviewKey =
  | 'button'
  | 'input'
  | 'textarea'
  | 'input-number'
  | 'select'
  | 'cascader'
  | 'tree-select'
  | 'auto-complete'
  | 'date-picker'
  | 'time-picker'
  | 'switch'
  | 'slider'
  | 'checkbox'
  | 'radio'
  | 'rate'
  | 'tag'
  | 'badge'
  | 'avatar'
  | 'statistic'
  | 'progress'
  | 'descriptions'
  | 'table'
  | 'timeline'
  | 'steps'
  | 'chart'
  | 'alert'
  | 'result'
  | 'empty'
  | 'tabs'
  | 'collapse'
  | 'segmented'
  | 'search-input'

interface UIShowcaseItem {
  key: string
  name: string
  category: UIShowcaseCategory
  summary: string
  preview: UIShowcasePreviewKey
  relatedBlockType: EditorComponentType
  keywords: string[]
}

const cascaderOptions = [
  {
    value: 'living-room',
    label: '客厅',
    children: [
      { value: 'light', label: '灯光' },
      { value: 'curtain', label: '窗帘' },
    ],
  },
  {
    value: 'bedroom',
    label: '主卧',
    children: [{ value: 'air-conditioner', label: '空调' }],
  },
]

const treeSelectOptions = [
  {
    title: '楼层一',
    value: 'floor-1',
    children: [
      { title: '客厅设备', value: 'floor-1-living-room' },
      { title: '餐厅设备', value: 'floor-1-dining-room' },
    ],
  },
  {
    title: '楼层二',
    value: 'floor-2',
    children: [{ title: '主卧设备', value: 'floor-2-master-room' }],
  },
]

const tableColumns = [
  { title: '设备', dataIndex: 'name', key: 'name', width: 92 },
  { title: '状态', dataIndex: 'status', key: 'status', width: 76 },
]

const tableDataSource = [
  { key: '1', name: '客厅灯', status: '在线' },
  { key: '2', name: '门锁', status: '告警' },
]

const uiShowcaseItems: UIShowcaseItem[] = [
  {
    key: 'button',
    name: '按钮',
    category: '基础交互',
    summary: '用于提交、保存、确认、执行等核心动作。',
    preview: 'button',
    relatedBlockType: 'scene-action',
    keywords: ['button', 'primary', '动作', '确认'],
  },
  {
    key: 'segmented',
    name: '分段控制器',
    category: '基础交互',
    summary: '用于模式切换、视图切换和状态分段选择。',
    preview: 'segmented',
    relatedBlockType: 'scene-action',
    keywords: ['segmented', '切换', '模式'],
  },
  {
    key: 'switch',
    name: '开关',
    category: '基础交互',
    summary: '用于开关型状态控制，例如设备启停。',
    preview: 'switch',
    relatedBlockType: 'light-control',
    keywords: ['switch', '开关', '启停'],
  },
  {
    key: 'slider',
    name: '滑块',
    category: '基础交互',
    summary: '适用于亮度、音量、温度和阈值调节。',
    preview: 'slider',
    relatedBlockType: 'climate-control',
    keywords: ['slider', '滑块', '调节'],
  },
  {
    key: 'rate',
    name: '评分',
    category: '基础交互',
    summary: '用于满意度、体验反馈和等级评估。',
    preview: 'rate',
    relatedBlockType: 'device-stat',
    keywords: ['rate', '评分', '反馈'],
  },
  {
    key: 'checkbox',
    name: '复选框',
    category: '基础交互',
    summary: '用于多项勾选和条件启用配置。',
    preview: 'checkbox',
    relatedBlockType: 'sensor-status',
    keywords: ['checkbox', '多选', '勾选'],
  },
  {
    key: 'radio',
    name: '单选框',
    category: '基础交互',
    summary: '用于模式、状态和规格单值选择。',
    preview: 'radio',
    relatedBlockType: 'climate-control',
    keywords: ['radio', '单选', '模式'],
  },
  {
    key: 'tag',
    name: '标签',
    category: '基础交互',
    summary: '用于状态标记、分类标识和场景标签。',
    preview: 'tag',
    relatedBlockType: 'alert-list',
    keywords: ['tag', '标签', '状态'],
  },
  {
    key: 'badge',
    name: '徽标数',
    category: '基础交互',
    summary: '用于告警数量、待办数量和通知角标。',
    preview: 'badge',
    relatedBlockType: 'alert-list',
    keywords: ['badge', '徽标', '角标'],
  },
  {
    key: 'avatar',
    name: '头像',
    category: '基础交互',
    summary: '用于用户、设备所有者与协作成员展示。',
    preview: 'avatar',
    relatedBlockType: 'camera-feed',
    keywords: ['avatar', '头像', '用户'],
  },
  {
    key: 'input',
    name: '输入框',
    category: '表单录入',
    summary: '用于名称、编号、备注等基础信息录入。',
    preview: 'input',
    relatedBlockType: 'device-grid',
    keywords: ['input', '文本', '录入'],
  },
  {
    key: 'textarea',
    name: '文本域',
    category: '表单录入',
    summary: '用于描述、脚本片段和长文本配置。',
    preview: 'textarea',
    relatedBlockType: 'alert-list',
    keywords: ['textarea', '多行', '说明'],
  },
  {
    key: 'input-number',
    name: '数字输入框',
    category: '表单录入',
    summary: '用于阈值、时长、数量和配额设置。',
    preview: 'input-number',
    relatedBlockType: 'energy-gauge',
    keywords: ['inputnumber', '数值', '阈值'],
  },
  {
    key: 'select',
    name: '选择器',
    category: '表单录入',
    summary: '用于枚举型选项选择与状态筛选。',
    preview: 'select',
    relatedBlockType: 'device-grid',
    keywords: ['select', '下拉', '筛选'],
  },
  {
    key: 'cascader',
    name: '级联选择',
    category: '表单录入',
    summary: '用于楼层、房间、设备的多级路径选择。',
    preview: 'cascader',
    relatedBlockType: 'curtain-control',
    keywords: ['cascader', '级联', '路径'],
  },
  {
    key: 'tree-select',
    name: '树选择',
    category: '表单录入',
    summary: '用于组织树、设备树和区域树选择。',
    preview: 'tree-select',
    relatedBlockType: 'sensor-status',
    keywords: ['tree', 'treeselect', '树选择'],
  },
  {
    key: 'auto-complete',
    name: '自动完成',
    category: '表单录入',
    summary: '用于设备编码、接口路径和快速建议输入。',
    preview: 'auto-complete',
    relatedBlockType: 'device-grid',
    keywords: ['autocomplete', '联想', '建议'],
  },
  {
    key: 'date-picker',
    name: '日期选择器',
    category: '表单录入',
    summary: '用于统计范围、报表周期和计划日期选择。',
    preview: 'date-picker',
    relatedBlockType: 'environment-chart',
    keywords: ['date', '日期', '周期'],
  },
  {
    key: 'time-picker',
    name: '时间选择器',
    category: '表单录入',
    summary: '用于定时任务、静音时段和策略时间设置。',
    preview: 'time-picker',
    relatedBlockType: 'scene-action',
    keywords: ['time', '时间', '定时'],
  },
  {
    key: 'search-input',
    name: '搜索框',
    category: '表单录入',
    summary: '用于关键字检索、模糊查询和快速定位。',
    preview: 'search-input',
    relatedBlockType: 'device-grid',
    keywords: ['search', '检索', '搜索'],
  },
  {
    key: 'statistic',
    name: '统计数值',
    category: '数据展示',
    summary: '用于展示在线数、告警数、日活等关键指标。',
    preview: 'statistic',
    relatedBlockType: 'device-stat',
    keywords: ['statistic', '指标', '统计'],
  },
  {
    key: 'progress',
    name: '进度条',
    category: '数据展示',
    summary: '用于发布进度、同步进度与处理完成度展示。',
    preview: 'progress',
    relatedBlockType: 'energy-gauge',
    keywords: ['progress', '进度', '完成度'],
  },
  {
    key: 'descriptions',
    name: '描述列表',
    category: '数据展示',
    summary: '用于设备详情、发布详情与资源属性展示。',
    preview: 'descriptions',
    relatedBlockType: 'door-lock',
    keywords: ['descriptions', '详情', '属性'],
  },
  {
    key: 'table',
    name: '表格',
    category: '数据展示',
    summary: '用于记录、资源、日志和设备清单展示。',
    preview: 'table',
    relatedBlockType: 'device-grid',
    keywords: ['table', '列表', '清单'],
  },
  {
    key: 'timeline',
    name: '时间线',
    category: '数据展示',
    summary: '用于事件追踪、操作日志和告警处理流程展示。',
    preview: 'timeline',
    relatedBlockType: 'alert-list',
    keywords: ['timeline', '时间线', '日志'],
  },
  {
    key: 'steps',
    name: '步骤条',
    category: '数据展示',
    summary: '用于发布流程、接入流程和编排流程展示。',
    preview: 'steps',
    relatedBlockType: 'scene-action',
    keywords: ['steps', '步骤', '流程'],
  },
  {
    key: 'chart',
    name: '图表',
    category: '数据展示',
    summary: '用于趋势、能耗、设备状态等统计可视化。',
    preview: 'chart',
    relatedBlockType: 'environment-chart',
    keywords: ['chart', '图表', '趋势'],
  },
  {
    key: 'alert',
    name: '警告提示',
    category: '反馈提示',
    summary: '用于风险提醒、操作提示和状态反馈。',
    preview: 'alert',
    relatedBlockType: 'alert-list',
    keywords: ['alert', '提示', '风险'],
  },
  {
    key: 'result',
    name: '结果页',
    category: '反馈提示',
    summary: '用于发布成功、导入完成和执行结果展示。',
    preview: 'result',
    relatedBlockType: 'scene-action',
    keywords: ['result', '结果', '完成'],
  },
  {
    key: 'empty',
    name: '空状态',
    category: '反馈提示',
    summary: '用于暂无数据、暂无记录和空白态提示。',
    preview: 'empty',
    relatedBlockType: 'device-stat',
    keywords: ['empty', '空状态', '暂无数据'],
  },
  {
    key: 'tabs',
    name: '标签页',
    category: '导航布局',
    summary: '用于多视图切换、多模块分区和信息聚合。',
    preview: 'tabs',
    relatedBlockType: 'device-stat',
    keywords: ['tabs', '标签页', '分区'],
  },
  {
    key: 'collapse',
    name: '折叠面板',
    category: '导航布局',
    summary: '用于分区信息折叠、说明展开与高级配置。',
    preview: 'collapse',
    relatedBlockType: 'sensor-status',
    keywords: ['collapse', '折叠', '展开'],
  },
]

function renderComponentPreview(preview: UIShowcasePreviewKey) {
  switch (preview) {
    case 'button':
      return (
        <Space wrap>
          <Button type="primary" size="small">
            保存
          </Button>
          <Button size="small">取消</Button>
        </Space>
      )
    case 'input':
      return <Input size="small" value="客厅主灯" readOnly />
    case 'textarea':
      return <Input.TextArea rows={3} value="用于填写组件说明、脚本片段或处理备注。" readOnly />
    case 'input-number':
      return <InputNumber size="small" value={36} style={{ width: '100%' }} readOnly />
    case 'select':
      return (
        <Select
          size="small"
          value="online"
          style={{ width: '100%' }}
          options={[
            { label: '在线', value: 'online' },
            { label: '离线', value: 'offline' },
          ]}
        />
      )
    case 'cascader':
      return <Cascader size="small" value={['living-room', 'light']} style={{ width: '100%' }} options={cascaderOptions} />
    case 'tree-select':
      return <TreeSelect size="small" style={{ width: '100%' }} value="floor-1-living-room" treeData={treeSelectOptions} />
    case 'auto-complete':
      return (
        <AutoComplete
          size="small"
          style={{ width: '100%' }}
          value="dev-light-01"
          options={[
            { value: 'dev-light-01' },
            { value: 'dev-lock-02' },
          ]}
        />
      )
    case 'date-picker':
      return <DatePicker size="small" style={{ width: '100%' }} />
    case 'time-picker':
      return <TimePicker size="small" style={{ width: '100%' }} />
    case 'switch':
      return <Switch checked size="small" />
    case 'slider':
      return <Slider value={58} tooltip={{ open: false }} />
    case 'checkbox':
      return (
        <Space direction="vertical" size={4}>
          <Checkbox checked>启用联动</Checkbox>
          <Checkbox>告警通知</Checkbox>
        </Space>
      )
    case 'radio':
      return (
        <Radio.Group value="auto" size="small">
          <Radio.Button value="auto">自动</Radio.Button>
          <Radio.Button value="manual">手动</Radio.Button>
        </Radio.Group>
      )
    case 'rate':
      return <Rate disabled defaultValue={4} />
    case 'tag':
      return (
        <Space wrap>
          <Tag color="processing">运行中</Tag>
          <Tag color="success">已启用</Tag>
        </Space>
      )
    case 'badge':
      return (
        <Space size={16}>
          <Badge count={6}>
            <Avatar shape="square">告</Avatar>
          </Badge>
          <Badge dot>
            <Typography.Text>未读通知</Typography.Text>
          </Badge>
        </Space>
      )
    case 'avatar':
      return (
        <Space>
          <Avatar>张</Avatar>
          <Avatar style={{ backgroundColor: '#1677ff' }}>李</Avatar>
        </Space>
      )
    case 'statistic':
      return <Statistic title="在线设备" value={128} valueStyle={{ fontSize: 24 }} />
    case 'progress':
      return <Progress percent={72} size="small" status="active" />
    case 'descriptions':
      return (
        <Descriptions size="small" column={1} colon={false} items={[
          { key: '1', label: '设备编码', children: 'LOCK-001' },
          { key: '2', label: '状态', children: '在线' },
        ]} />
      )
    case 'table':
      return <Table size="small" rowKey="key" columns={tableColumns} dataSource={tableDataSource} pagination={false} scroll={{ x: 180 }} />
    case 'timeline':
      return (
        <Timeline
          items={[
            { children: '09:20 设备上线' },
            { children: '09:32 接收告警' },
          ]}
        />
      )
    case 'steps':
      return <Steps current={1} size="small" items={[{ title: '设计' }, { title: '打包' }, { title: '发布' }]} />
    case 'chart':
      return (
        <div style={{ display: 'flex', alignItems: 'flex-end', gap: 8, height: 88, padding: '0 4px' }}>
          {[42, 68, 54, 80, 60].map((value, index) => (
            <div
              key={`${value}-${index}`}
              style={{
                flex: 1,
                height: `${value}px`,
                borderRadius: 8,
                background: index === 3 ? '#1677ff' : 'rgba(22,119,255,0.35)',
              }}
            />
          ))}
        </div>
      )
    case 'alert':
      return <Alert showIcon type="warning" message="检测到异常告警策略，请尽快处理。" />
    case 'result':
      return <Result status="success" title="发布完成" subTitle="应用包已推送到目标环境。" />
    case 'empty':
      return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无设备数据" />
    case 'tabs':
      return <Tabs size="small" activeKey="1" items={[{ key: '1', label: '总览', children: '概览视图' }, { key: '2', label: '日志', children: '日志视图' }]} />
    case 'collapse':
      return <Collapse size="small" items={[{ key: '1', label: '高级配置', children: '展示高级参数与说明。' }]} />
    case 'segmented':
      return <Segmented block options={['概览', '设备', '告警']} value="设备" />
    case 'search-input':
      return <Input.Search size="small" placeholder="搜索设备 / 组件" defaultValue="客厅" />
    default:
      return null
  }
}

export function ComponentLibraryPage() {
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')
  const [category, setCategory] = useState<UIShowcaseCategory | ''>('')
  const [activeKey, setActiveKey] = useState(uiShowcaseItems[0]?.key ?? 'button')
  const [detailVisible, setDetailVisible] = useState(false)
  const addBlock = useEditorWorkspaceStore((state) => state.addBlock)

  const categories = useMemo(
    () => Array.from(new Set(uiShowcaseItems.map((item) => item.category))),
    [],
  )

  const filteredItems = useMemo(() => {
    const lowerKeyword = keyword.trim().toLowerCase()
    return uiShowcaseItems.filter((item) => {
      const matchesKeyword =
        !lowerKeyword ||
        item.name.toLowerCase().includes(lowerKeyword) ||
        item.summary.toLowerCase().includes(lowerKeyword) ||
        item.keywords.some((entry) => entry.toLowerCase().includes(lowerKeyword))
      const matchesCategory = !category || item.category === category
      return matchesKeyword && matchesCategory
    })
  }, [category, keyword])

  useEffect(() => {
    if (filteredItems.length > 0 && !filteredItems.some((item) => item.key === activeKey)) {
      setActiveKey(filteredItems[0].key)
    }
  }, [activeKey, filteredItems])

  const selectedItem = useMemo(
    () => filteredItems.find((item) => item.key === activeKey) ?? uiShowcaseItems.find((item) => item.key === activeKey) ?? filteredItems[0] ?? uiShowcaseItems[0],
    [activeKey, filteredItems],
  )

  const paletteCategoryCount = useMemo(
    () => Array.from(new Set(paletteItems.map((item) => item.category))).length,
    [],
  )

  const handleAddToWorkspace = (type: EditorComponentType) => {
    const block = addBlock(type)
    message.success(`组件“${block.name}”已加入当前工作台`)
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '常用组件', value: uiShowcaseItems.length, suffix: '种' }} />
        <StatisticCard statistic={{ title: '当前命中', value: filteredItems.length, suffix: '种' }} />
        <StatisticCard statistic={{ title: '组件分类', value: categories.length, suffix: '类' }} />
        <StatisticCard
          statistic={{
            title: '低代码资产',
            value: paletteItems.length,
            suffix: '种',
            description: `工作台可用分类 ${paletteCategoryCount} 类`,
          }}
        />
      </div>

      <Alert
        showIcon
        type="info"
        message="组件库支持关键字检索、分类筛选、Card 网格浏览与工作台联动"
        description="页面内已按 Card 形式集中展示常用 UI 组件，可直接查看按钮、输入框、开关、滑块、图表等示例，并选择对应低代码资产加入当前工作台。"
      />

      <ProCard title="组件筛选" extra={<Tag color="processing">产品库浏览模式</Tag>}>
        <QueryFilter defaultCollapsed={false} submitter={false} collapsed={false}>
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="组件名称 / 简介 / 标签"
            fieldProps={{
              prefix: <SearchOutlined />,
              value: keyword,
              onChange: (event) => setKeyword(event.target.value),
            }}
          />
          <ProFormSelect
            name="category"
            label="分类"
            options={categories.map((item) => ({ label: item, value: item }))}
            fieldProps={{
              allowClear: true,
              value: category || undefined,
              onChange: (value) => setCategory((value as UIShowcaseCategory | undefined) ?? ''),
            }}
          />
        </QueryFilter>
      </ProCard>

      <ProCard title={`常用 UI 组件卡片墙（${filteredItems.length}）`} extra={<Tag color="cyan">全部组件以 Card 网格展示</Tag>}>
        {filteredItems.length > 0 ? (
          <List
            grid={{ gutter: 16, column: 4 }}
            dataSource={filteredItems}
            renderItem={(item) => (
              <List.Item>
                <Card
                  size="small"
                  title={item.name}
                  extra={<Tag color={item.key === selectedItem?.key ? 'processing' : 'default'}>{item.category}</Tag>}
                  styles={{ body: { minHeight: 250 } }}
                  actions={[
                    <Button
                      key="view"
                      type="link"
                      size="small"
                      icon={<EyeOutlined />}
                      onClick={() => {
                        setActiveKey(item.key)
                        setDetailVisible(true)
                      }}
                    >
                      查看示例
                    </Button>,
                    <Button
                      key="add"
                      type="link"
                      size="small"
                      icon={<AppstoreAddOutlined />}
                      onClick={() => handleAddToWorkspace(item.relatedBlockType)}
                    >
                      加入工作台
                    </Button>,
                  ]}
                >
                  <Space direction="vertical" size={12} style={{ width: '100%' }}>
                    <Typography.Text type="secondary">{item.summary}</Typography.Text>
                    <div
                      style={{ minHeight: 104, display: 'flex', alignItems: 'center', cursor: 'pointer' }}
                      onClick={() => {
                        setActiveKey(item.key)
                        setDetailVisible(true)
                      }}
                    >
                      {renderComponentPreview(item.preview)}
                    </div>
                    <Space wrap>
                      {item.keywords.slice(0, 2).map((entry) => (
                        <Tag key={entry}>{entry}</Tag>
                      ))}
                    </Space>
                  </Space>
                </Card>
              </List.Item>
            )}
          />
        ) : (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前筛选条件下无匹配组件" />
        )}
      </ProCard>

      <Drawer
        title={selectedItem ? `${selectedItem.name} 组件详情` : '组件详情'}
        width={560}
        open={detailVisible}
        onClose={() => setDetailVisible(false)}
      >
        {selectedItem ? (
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <Space wrap size={[8, 8]}>
              <Tag color="blue">{selectedItem.name}</Tag>
              <Tag color="processing">{selectedItem.category}</Tag>
              <Tag color="gold">
                关联工作台组件：{paletteItems.find((item) => item.type === selectedItem.relatedBlockType)?.name ?? selectedItem.relatedBlockType}
              </Tag>
            </Space>
            <Typography.Text type="secondary">{selectedItem.summary}</Typography.Text>
            <Card size="small" title="当前组件示例" bordered={false} style={{ background: '#fafcff' }}>
              {renderComponentPreview(selectedItem.preview)}
            </Card>
            <Space direction="vertical" size={8} style={{ width: '100%' }}>
              <Typography.Text code>
                {paletteItems.find((item) => item.type === selectedItem.relatedBlockType)?.defaultApiBinding ?? '--'}
              </Typography.Text>
              <Typography.Text>
                默认交互：{paletteItems.find((item) => item.type === selectedItem.relatedBlockType)?.defaultInteractionLabel ?? '--'}
              </Typography.Text>
            </Space>
            <Space wrap>
              <Button
                type="primary"
                icon={<AppstoreAddOutlined />}
                onClick={() => handleAddToWorkspace(selectedItem.relatedBlockType)}
              >
                加入当前工作台
              </Button>
              <Button icon={<RightOutlined />} onClick={() => navigate('/ide/designer')}>
                前往布局设计器
              </Button>
              <Button icon={<EyeOutlined />} onClick={() => navigate('/ide/preview')}>
                打开实时预览页
              </Button>
            </Space>
          </Space>
        ) : (
          <Empty description="暂无可预览组件" />
        )}
      </Drawer>
    </Space>
  )
}
