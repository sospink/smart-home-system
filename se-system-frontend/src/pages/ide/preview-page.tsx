import { EyeOutlined, LaptopOutlined } from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Button, Space, Tag, Typography, message } from 'antd'
import { useNavigate } from 'react-router-dom'

import { WorkspacePreviewStage } from '../../components/ide/workspace-preview-stage'
import { useEditorWorkspaceStore } from '../../stores/editor-workspace-store'

// 合同第28条：修改配置后需支持实时预览与调试，并提供独立预览入口。
export function PreviewPage() {
  const navigate = useNavigate()
  const projectName = useEditorWorkspaceStore((state) => state.projectName)
  const targetType = useEditorWorkspaceStore((state) => state.targetType)
  const activeLanguage = useEditorWorkspaceStore((state) => state.activeLanguage)
  const codeMap = useEditorWorkspaceStore((state) => state.codeMap)
  const blocks = useEditorWorkspaceStore((state) => state.blocks)

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '预览项目', value: projectName }} />
        <StatisticCard statistic={{ title: '当前终端', value: targetType }} />
        <StatisticCard statistic={{ title: '画布组件', value: blocks.length, suffix: '个' }} />
        <StatisticCard statistic={{ title: '页面能力', value: '实时预览', description: '修改即看效果 + 可触发调试' }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard title="实时预览舞台" colSpan="68%">
          <WorkspacePreviewStage blocks={blocks} projectName={projectName} />
        </ProCard>
        <ProCard title="调试面板" colSpan="32%">
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <ProCard title="预览上下文" size="small">
              <Space direction="vertical" size={10} style={{ width: '100%' }}>
                <Tag color="processing">当前代码模式：{activeLanguage}</Tag>
                <Tag color="blue">WebSocket 状态：已接入前端壳</Tag>
                <Tag color="gold">目标应用：{targetType}</Tag>
              </Space>
            </ProCard>
            <ProCard title="调试输出" size="small">
              <Typography.Paragraph className="code-editor-snippet">
                {codeMap[activeLanguage].slice(0, 320)}
              </Typography.Paragraph>
            </ProCard>
            <Space direction="vertical" size={10} style={{ width: '100%' }}>
              <Button type="primary" icon={<EyeOutlined />} onClick={() => message.success('已执行一次预览调试动作')}>
                触发预览调试
              </Button>
              <Button icon={<LaptopOutlined />} onClick={() => navigate('/ide/editor')}>
                返回低代码编辑器
              </Button>
              <Button onClick={() => navigate('/ide/code-editor')}>打开代码编辑器</Button>
            </Space>
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  )
}
