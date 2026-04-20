import {
  DeleteOutlined,
  DragOutlined,
  EyeOutlined,
  PlusOutlined,
  VerticalAlignBottomOutlined,
  VerticalAlignTopOutlined,
} from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { Button, Empty, Input, Select, Space, Tag, Typography, message } from 'antd'
import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { WorkspacePreviewStage } from '../../components/ide/workspace-preview-stage'
import {
  accentMap,
  accentOptions,
  paletteItems,
  type EditorComponentType,
} from '../../features/ide/workspace-schema'
import { useEditorWorkspaceStore } from '../../stores/editor-workspace-store'

// 合同第24条：可视化页面设计工具需具备拖拽布局、顺序调整与画布属性配置能力。
export function VisualDesignerPage() {
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')
  const [category, setCategory] = useState<string>('')
  const projectName = useEditorWorkspaceStore((state) => state.projectName)
  const blocks = useEditorWorkspaceStore((state) => state.blocks)
  const selectedBlockId = useEditorWorkspaceStore((state) => state.selectedBlockId)
  const addBlock = useEditorWorkspaceStore((state) => state.addBlock)
  const selectBlock = useEditorWorkspaceStore((state) => state.selectBlock)
  const updateSelectedBlock = useEditorWorkspaceStore((state) => state.updateSelectedBlock)
  const removeSelectedBlock = useEditorWorkspaceStore((state) => state.removeSelectedBlock)
  const moveSelectedBlock = useEditorWorkspaceStore((state) => state.moveSelectedBlock)

  const filteredPalette = useMemo(() => {
    return paletteItems.filter((item) => {
      const lowerKeyword = keyword.trim().toLowerCase()
      const matchesKeyword =
        !lowerKeyword ||
        item.name.toLowerCase().includes(lowerKeyword) ||
        item.summary.toLowerCase().includes(lowerKeyword)
      const matchesCategory = !category || item.category === category

      return matchesKeyword && matchesCategory
    })
  }, [category, keyword])

  const selectedBlock =
    blocks.find((block) => block.id === selectedBlockId) ?? blocks[0] ?? null

  const handleAddBlock = (type: EditorComponentType) => {
    addBlock(type)
    message.success('组件已加入设计画布')
  }

  const handleDragStart = (
    event: React.DragEvent<HTMLDivElement>,
    type: EditorComponentType,
  ) => {
    event.dataTransfer.setData('text/plain', type)
  }

  const handleCanvasDrop = (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault()
    const type = event.dataTransfer.getData('text/plain') as EditorComponentType
    if (type) {
      handleAddBlock(type)
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{ title: '可布局组件', value: paletteItems.length, suffix: '种' }}
        />
        <StatisticCard statistic={{ title: '画布区块', value: blocks.length, suffix: '个' }} />
        <StatisticCard
          statistic={{
            title: '设计模式',
            value: '布局优先',
            description: '用于画布编排与结构设计',
          }}
        />
        <StatisticCard
          statistic={{
            title: '页面能力',
            value: '布局编排',
            description: '拖拽布局 + 顺序调整 + 属性配置',
          }}
        />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard title="布局组件区" colSpan="24%">
          <QueryFilter defaultCollapsed={false} submitter={false} collapsed={false}>
            <ProFormText
              name="keyword"
              label="关键字"
              fieldProps={{
                value: keyword,
                onChange: (event) => setKeyword(event.target.value),
              }}
              placeholder="组件名称 / 用途"
            />
            <ProFormSelect
              name="category"
              label="分类"
              fieldProps={{
                value: category || undefined,
                onChange: (value: string | undefined) => setCategory(value ?? ''),
              }}
              options={[
                { label: '数据展示', value: '数据展示' },
                { label: '设备控制', value: '设备控制' },
                { label: '告警联动', value: '告警联动' },
              ]}
            />
          </QueryFilter>

          <div className="low-code-palette">
            {filteredPalette.map((item) => (
              <div
                key={item.type}
                className="low-code-palette__item"
                draggable
                onDragStart={(event) => handleDragStart(event, item.type)}
              >
                <Space direction="vertical" size={8} style={{ width: '100%' }}>
                  <Space size={8} wrap>
                    <Tag color="blue">{item.category}</Tag>
                    <Typography.Text strong>{item.name}</Typography.Text>
                  </Space>
                  <Typography.Text type="secondary">{item.summary}</Typography.Text>
                  <Typography.Text code>{item.defaultApiBinding}</Typography.Text>
                  <Space size={8} wrap>
                    <Button
                      size="small"
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => handleAddBlock(item.type)}
                    >
                      添加到画布
                    </Button>
                    <Tag icon={<DragOutlined />}>可拖入</Tag>
                  </Space>
                </Space>
              </div>
            ))}
          </div>
        </ProCard>

        <ProCard title="可视化布局画布" colSpan="46%">
          <div
            className="low-code-canvas"
            onDragOver={(event) => event.preventDefault()}
            onDrop={handleCanvasDrop}
          >
            {blocks.length === 0 ? (
              <Empty
                description='拖入左侧组件到画布，或点击“添加到画布”'
                image={Empty.PRESENTED_IMAGE_SIMPLE}
              />
            ) : (
              <div className="low-code-canvas__stack">
                {blocks.map((block) => {
                  const accent = accentMap[block.accent]
                  const active = block.id === (selectedBlock?.id ?? '')

                  return (
                    <div
                      key={block.id}
                      className={`low-code-canvas__block ${active ? 'low-code-canvas__block--active' : ''}`}
                      onClick={() => selectBlock(block.id)}
                      style={{
                        borderColor: accent.border,
                        background: accent.background,
                      }}
                    >
                      <Space direction="vertical" size={8} style={{ width: '100%' }}>
                        <Space size={8} wrap>
                          <Tag color={accent.tag}>{block.name}</Tag>
                          <Typography.Text type="secondary">{block.roomName}</Typography.Text>
                        </Space>
                        <Typography.Title level={5} style={{ margin: 0 }}>
                          {block.title}
                        </Typography.Title>
                        <Typography.Text type="secondary">{block.subtitle}</Typography.Text>
                        <Space size={8} wrap>
                          <Typography.Text code>{block.apiBinding}</Typography.Text>
                          <Tag bordered={false}>{block.interactionLabel}</Tag>
                        </Space>
                      </Space>
                    </div>
                  )
                })}
              </div>
            )}
          </div>
        </ProCard>

        <ProCard title="布局属性配置区" colSpan="30%">
          {selectedBlock ? (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <Input
                value={selectedBlock.title}
                addonBefore="标题"
                onChange={(event) => updateSelectedBlock({ title: event.target.value })}
              />
              <Input.TextArea
                value={selectedBlock.subtitle}
                rows={3}
                onChange={(event) =>
                  updateSelectedBlock({ subtitle: event.target.value })
                }
                placeholder="请输入组件说明"
              />
              <Input
                value={selectedBlock.roomName}
                addonBefore="房间"
                onChange={(event) => updateSelectedBlock({ roomName: event.target.value })}
              />
              <Input
                value={selectedBlock.apiBinding}
                addonBefore="API"
                onChange={(event) =>
                  updateSelectedBlock({ apiBinding: event.target.value })
                }
              />
              <Input
                value={selectedBlock.interactionLabel}
                addonBefore="交互"
                onChange={(event) =>
                  updateSelectedBlock({ interactionLabel: event.target.value })
                }
              />
              <div>
                <Typography.Text strong>主题色</Typography.Text>
                <Select
                  style={{ width: '100%', marginTop: 8 }}
                  value={selectedBlock.accent}
                  onChange={(value) =>
                    updateSelectedBlock({
                      accent: value ?? 'blue',
                    })
                  }
                  options={accentOptions}
                />
              </div>
              <Space wrap>
                <Button
                  icon={<VerticalAlignTopOutlined />}
                  onClick={() => moveSelectedBlock('up')}
                >
                  上移
                </Button>
                <Button
                  icon={<VerticalAlignBottomOutlined />}
                  onClick={() => moveSelectedBlock('down')}
                >
                  下移
                </Button>
                <Button
                  danger
                  icon={<DeleteOutlined />}
                  onClick={() => {
                    removeSelectedBlock()
                    message.success('已移除选中区块')
                  }}
                >
                  移除区块
                </Button>
              </Space>
              <Button
                type="primary"
                icon={<EyeOutlined />}
                onClick={() => navigate('/ide/preview')}
              >
                打开实时预览
              </Button>
            </Space>
          ) : (
            <Empty description="请选择一个布局区块进行配置" />
          )}
        </ProCard>
      </ProCard>

      <ProCard title="布局预览区">
        <WorkspacePreviewStage blocks={blocks} projectName={projectName} compact />
      </ProCard>
    </Space>
  )
}
