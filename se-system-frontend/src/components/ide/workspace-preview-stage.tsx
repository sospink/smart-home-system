import { Button, Empty, Space, Tag, Typography } from 'antd'

import { accentMap, type CanvasBlock } from '../../features/ide/workspace-schema'

interface WorkspacePreviewStageProps {
  blocks: CanvasBlock[]
  projectName: string
  compact?: boolean
}

export function WorkspacePreviewStage({
  blocks,
  projectName,
  compact = false,
}: WorkspacePreviewStageProps) {
  if (blocks.length === 0) {
    return (
      <div className={`workspace-preview-stage ${compact ? 'workspace-preview-stage--compact' : ''}`}>
        <Empty
          description="当前还没有可预览的画布组件"
          image={Empty.PRESENTED_IMAGE_SIMPLE}
        />
      </div>
    )
  }

  return (
    <div className={`workspace-preview-stage ${compact ? 'workspace-preview-stage--compact' : ''}`}>
      <div className="workspace-preview-stage__header">
        <div>
          <Typography.Text strong>{projectName}</Typography.Text>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            预览区会随低代码配置与代码编辑同步更新
          </Typography.Paragraph>
        </div>
        <Tag color="processing">实时预览</Tag>
      </div>
      <div className="workspace-preview-stage__grid">
        {blocks.map((block) => {
          const accent = accentMap[block.accent]
          return (
            <div
              key={block.id}
              className="workspace-preview-stage__card"
              style={{
                borderColor: accent.border,
                background: accent.background,
              }}
            >
              <Space direction="vertical" size={8} style={{ width: '100%' }}>
                <Space wrap size={8}>
                  <Tag color={accent.tag}>{block.name}</Tag>
                  <Tag bordered={false}>{block.roomName}</Tag>
                </Space>
                <Typography.Title level={5} style={{ margin: 0 }}>
                  {block.title}
                </Typography.Title>
                <Typography.Text type="secondary">{block.subtitle}</Typography.Text>
                <Typography.Text code>{block.apiBinding}</Typography.Text>
                <Button type="primary" size="small">
                  {block.interactionLabel}
                </Button>
              </Space>
            </div>
          )
        })}
      </div>
    </div>
  )
}
