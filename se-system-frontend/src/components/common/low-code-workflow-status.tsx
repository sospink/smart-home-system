import { ApiOutlined, CodeOutlined, EyeOutlined, ProjectOutlined, RocketOutlined } from '@ant-design/icons'
import { ProCard } from '@ant-design/pro-components'
import { Button, Descriptions, Space, Steps, Tag, Tooltip, Typography } from 'antd'
import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'

import type { AmisProjectPageResult } from '../../types/api'

type WorkflowStepKey = 'editor' | 'preview' | 'code' | 'publish'

interface LowCodeWorkflowStatusProps {
  current: WorkflowStepKey
  projectPage?: AmisProjectPageResult
  loading?: boolean
  extra?: ReactNode
  projectId?: number
  showActions?: boolean
}

const workflowSteps: Array<{ key: WorkflowStepKey; title: string; icon: ReactNode }> = [
  { key: 'editor', title: '低代码编辑', icon: <ProjectOutlined /> },
  { key: 'preview', title: '实时预览', icon: <EyeOutlined /> },
  { key: 'code', title: '代码编辑', icon: <CodeOutlined /> },
  { key: 'publish', title: '发布与分享', icon: <RocketOutlined /> },
]

function formatDateTime(value?: string) {
  if (!value) {
    return '--'
  }

  return value.replace('T', ' ').replace(/\+.*$/, '')
}

// 合同第5、24、25、28条：统一呈现应用开发工作台从创建、编辑、预览到发布的工作流状态。
export function LowCodeWorkflowStatus({ current, projectPage, loading, extra, projectId, showActions = true }: LowCodeWorkflowStatusProps) {
  const navigate = useNavigate()
  const effectiveProjectId = projectPage?.project.id ?? projectId ?? 0
  const activeIndex = Math.max(0, workflowSteps.findIndex((step) => step.key === current))
  const apiBindings = projectPage?.api_bindings ?? []
  const logicBindings = projectPage?.logic_bindings ?? []

  return (
    <ProCard
      className="low-code-workflow-card"
      title="项目工作流"
      loading={loading}
      extra={extra}
    >
      <Space direction="vertical" size={16} style={{ width: '100%' }}>
        <Steps
          size="small"
          current={activeIndex}
          items={workflowSteps.map((step) => ({
            title: step.title,
            icon: step.icon,
          }))}
        />

        <Descriptions
          size="small"
          column={4}
          bordered
          items={[
            {
              key: 'project',
              label: '当前项目',
              children: (
                <Typography.Text strong ellipsis={{ tooltip: projectPage?.project.name ?? '未选择项目' }}>
                  {projectPage?.project.name ?? '未选择项目'}
                </Typography.Text>
              ),
            },
            {
              key: 'target',
              label: '目标类型',
              children: projectPage?.project.target_type ?? '--',
            },
            {
              key: 'components',
              label: '组件数量',
              children: `${projectPage?.component_count ?? 0} 个`,
            },
            {
              key: 'modules',
              label: '模块数量',
              children: `${projectPage?.module_count ?? 0} 个`,
            },
            {
              key: 'savedAt',
              label: '最近保存',
              children: formatDateTime(projectPage?.last_saved_at),
            },
            {
              key: 'status',
              label: '保存状态',
              children: projectPage?.has_custom_schema ? <Tag color="success">已保存自定义页面</Tag> : <Tag color="blue">默认初始化页面</Tag>,
            },
            {
              key: 'apis',
              label: '数据绑定',
              span: 2,
              children: (
                <Space size={[4, 4]} wrap>
                  {apiBindings.length ? (
                    <Tooltip title={apiBindings.slice(0, 4).map((item) => item.label).join('、')}>
                      <Tag icon={<ApiOutlined />} color="processing">已绑定 {apiBindings.length} 个数据源</Tag>
                    </Tooltip>
                  ) : <Typography.Text type="secondary">暂无数据绑定</Typography.Text>}
                </Space>
              ),
            },
            {
              key: 'logic',
              label: '业务逻辑',
              span: 4,
              children: (
                <Space size={[4, 4]} wrap>
                  {logicBindings.length ? logicBindings.slice(0, 4).map((item) => (
                    <Tooltip key={`${item.label}-${item.action}-${item.target}`} title={`${item.action}：${item.target}`}>
                      <Tag color="gold">{item.label}</Tag>
                    </Tooltip>
                  )) : <Typography.Text type="secondary">暂无业务逻辑绑定</Typography.Text>}
                </Space>
              ),
            },
          ]}
        />

        {showActions ? (
          <Space size={[8, 8]} wrap>
            <Button onClick={() => navigate(effectiveProjectId > 0 ? `/ide/editor?projectId=${effectiveProjectId}` : '/ide/editor')}>
              低代码编辑器
            </Button>
            <Button onClick={() => navigate(effectiveProjectId > 0 ? `/ide/preview?projectId=${effectiveProjectId}` : '/ide/preview')}>
              实时预览
            </Button>
            <Button onClick={() => navigate(effectiveProjectId > 0 ? `/ide/code-editor?projectId=${effectiveProjectId}` : '/ide/code-editor')}>
              代码编辑器
            </Button>
            <Button type="primary" onClick={() => navigate(effectiveProjectId > 0 ? `/ide/publish?projectId=${effectiveProjectId}` : '/ide/publish')}>
              发布与分享
            </Button>
          </Space>
        ) : null}
      </Space>
    </ProCard>
  )
}
