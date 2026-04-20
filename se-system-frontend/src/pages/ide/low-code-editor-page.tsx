import '@puckeditor/core/dist/index.css'

import {
  CodeOutlined,
  EyeOutlined,
  ReloadOutlined,
  SaveOutlined,
} from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Puck, Render } from '@puckeditor/core'
import { Button, Input, Segmented, Space, Tag, Typography, message } from 'antd'
import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import {
  convertBlocksToPuckData,
  convertPuckDataToBlocks,
  puckConfig,
  type SmartHomePuckData,
} from '../../features/ide/puck-config'
import { accentMap } from '../../features/ide/workspace-schema'
import { useEditorWorkspaceStore } from '../../stores/editor-workspace-store'

export function LowCodeEditorPage() {
  const navigate = useNavigate()
  const projectName = useEditorWorkspaceStore((state) => state.projectName)
  const targetType = useEditorWorkspaceStore((state) => state.targetType)
  const blocks = useEditorWorkspaceStore((state) => state.blocks)
  const selectedBlockId = useEditorWorkspaceStore((state) => state.selectedBlockId)
  const setProjectName = useEditorWorkspaceStore((state) => state.setProjectName)
  const setTargetType = useEditorWorkspaceStore((state) => state.setTargetType)
  const replaceBlocks = useEditorWorkspaceStore((state) => state.replaceBlocks)

  const derivedData = useMemo(() => convertBlocksToPuckData(blocks), [blocks])
  const [editorData, setEditorData] = useState<SmartHomePuckData>(derivedData)

  useEffect(() => {
    setEditorData(derivedData)
  }, [derivedData])

  const selectedBlock = useMemo(
    () => blocks.find((item) => item.id === selectedBlockId) ?? blocks[0] ?? null,
    [blocks, selectedBlockId],
  )

  const completionPercent = useMemo(() => {
    const coverage = Math.min(blocks.length / 6, 1) * 60
    const previewReady = blocks.length > 0 ? 25 : 0
    const bindingReady = selectedBlock?.apiBinding ? 15 : 0
    return Math.round(coverage + previewReady + bindingReady)
  }, [blocks.length, selectedBlock?.apiBinding])

  const handleEditorChange = (nextData: SmartHomePuckData) => {
    setEditorData(nextData)
    replaceBlocks(convertPuckDataToBlocks(nextData))
  }

  const handleSave = () => {
    replaceBlocks(convertPuckDataToBlocks(editorData), selectedBlockId)
    message.success('已将低代码画布同步到工作区')
  }

  const handleReset = () => {
    setEditorData(derivedData)
    replaceBlocks(convertPuckDataToBlocks(derivedData), selectedBlockId)
    message.success('已从当前工作区恢复低代码画布')
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '当前项目', value: projectName }} />
        <StatisticCard statistic={{ title: '低代码内核', value: 'Puck' }} />
        <StatisticCard statistic={{ title: '画布组件', value: editorData.content?.length ?? 0, suffix: '个' }} />
        <StatisticCard
          statistic={{
            title: '完成度',
            value: `${completionPercent}%`,
            description: '拖拽、属性配置、预览已联通',
          }}
        />
      </div>

      <ProCard title="项目配置">
        <Space direction="vertical" size={16} style={{ width: '100%' }}>
          <div className="api-platform-meta-grid" style={{ gridTemplateColumns: 'repeat(2, minmax(0, 1fr))' }}>
            <div className="api-platform-meta-card">
              <Typography.Text strong>项目名称</Typography.Text>
              <Input
                value={projectName}
                placeholder="请输入项目名称"
                onChange={(event) => setProjectName(event.target.value)}
              />
            </div>
            <div className="api-platform-meta-card">
              <Typography.Text strong>目标应用类型</Typography.Text>
              <Segmented
                block
                value={targetType}
                options={[
                  { label: 'Web', value: 'Web' },
                  { label: 'H5', value: 'H5' },
                ]}
                onChange={(value) => setTargetType(value as 'Web' | 'H5')}
              />
            </div>
          </div>

          <Space size={[8, 8]} wrap>
            <Tag color="blue">Puck 低代码工作台</Tag>
            <Tag color="processing">属性配置</Tag>
            <Tag color="gold">实时预览</Tag>
          </Space>

          <div className="api-platform-meta-grid" style={{ gridTemplateColumns: 'minmax(0, 2fr) minmax(320px, 1fr)' }}>
            <div className="api-platform-meta-card">
              <Typography.Text strong>工作台操作</Typography.Text>
              <Space size={[8, 8]} wrap>
                <Button type="primary" icon={<SaveOutlined />} onClick={handleSave}>
                  保存到工作区
                </Button>
                <Button icon={<ReloadOutlined />} onClick={handleReset}>
                  从工作区恢复
                </Button>
                <Button icon={<EyeOutlined />} onClick={() => navigate('/ide/preview')}>
                  打开实时预览
                </Button>
                <Button icon={<CodeOutlined />} onClick={() => navigate('/ide/code-editor')}>
                  打开代码编辑器
                </Button>
              </Space>
            </div>

            <div className="api-platform-meta-card">
              <Typography.Text strong>当前选中区块</Typography.Text>
              {selectedBlock ? (
                <Space direction="vertical" size={8} style={{ width: '100%' }}>
                  <Typography.Text strong>{selectedBlock.title}</Typography.Text>
                  <Typography.Text type="secondary">{selectedBlock.subtitle}</Typography.Text>
                  <Typography.Text>接口绑定：{selectedBlock.apiBinding}</Typography.Text>
                  <Typography.Text>部署房间：{selectedBlock.roomName}</Typography.Text>
                  <Space wrap>
                    <Tag color={accentMap[selectedBlock.accent].tag}>主题色：{selectedBlock.accent}</Tag>
                    <Tag>{selectedBlock.interactionLabel}</Tag>
                  </Space>
                </Space>
              ) : (
                <Typography.Text type="secondary">请先在画布中选择一个区块。</Typography.Text>
              )}
            </div>
          </div>
        </Space>
      </ProCard>

      <ProCard title="Puck 低代码编辑器">
        <div className="puck-editor-shell">
          <Puck config={puckConfig} data={editorData} onPublish={handleEditorChange} onChange={handleEditorChange} />
        </div>
      </ProCard>

      <ProCard title="实时预览画布" extra={<Tag color="cyan">与当前编辑内容同步</Tag>}>
        <div className="puck-live-preview">
          <Render config={puckConfig} data={editorData} />
        </div>
      </ProCard>
    </Space>
  )
}
