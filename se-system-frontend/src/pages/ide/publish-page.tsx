import {
  CopyOutlined,
  ExportOutlined,
  EyeOutlined,
  RocketOutlined,
} from '@ant-design/icons'
import {
  ProCard,
  ProForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
  type ProColumns,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Button, Empty, QRCode, Skeleton, Space, Tag, Typography } from 'antd'
import { useEffect, useMemo } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'

import { getRequestErrorDescription } from '../../lib/request'
import { getAmisProjectPage } from '../../services/amis'
import { listProjects } from '../../services/projects'
import { listReleases, quickPublishProject } from '../../services/releases'
import { useActiveProjectStore } from '../../stores/active-project-store'
import type { AppReleaseItem, QuickPublishPayload, QuickPublishResult } from '../../types/api'

interface PublishFormValues {
  version?: string
  environment?: string
  summary?: string
}

function nextVersionCode(current?: string) {
  const matched = /^v(\d+)\.(\d+)\.(\d+)$/.exec(current ?? '')
  if (!matched) {
    return 'v1.0.1'
  }

  return `v${matched[1]}.${matched[2]}.${Number(matched[3]) + 1}`
}

function formatDateTime(value?: string) {
  if (!value) {
    return '--'
  }

  return value.replace('T', ' ').replace(/\+.*$/, '')
}

// 合同第29、30、31、32、33、34条：发布与分享页负责把低代码项目一键发布为可访问 H5，并展示访问地址与二维码。
export function PublishPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const params = useParams()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const requestedProjectId = Number(searchParams.get('projectId') ?? params.projectId ?? '0')
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId)
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId)

  const latestProjectQuery = useQuery({
    queryKey: ['publish-latest-project'],
    queryFn: () => listProjects({ page: 1, pageSize: 1 }),
    enabled: requestedProjectId <= 0 && !activeProjectId,
  })

  const effectiveProjectId = useMemo(() => {
    if (requestedProjectId > 0) {
      return requestedProjectId
    }
    if (activeProjectId && activeProjectId > 0) {
      return activeProjectId
    }
    return latestProjectQuery.data?.items?.[0]?.id ?? 0
  }, [activeProjectId, latestProjectQuery.data?.items, requestedProjectId])

  const projectPageQuery = useQuery({
    queryKey: ['publish-amis-project-page', effectiveProjectId],
    queryFn: () => getAmisProjectPage(effectiveProjectId),
    enabled: effectiveProjectId > 0,
  })

  const releasesQuery = useQuery({
    queryKey: ['publish-releases', effectiveProjectId],
    queryFn: () => listReleases({ page: 1, pageSize: 20, projectId: effectiveProjectId }),
    enabled: effectiveProjectId > 0,
  })

  const latestRelease = releasesQuery.data?.items?.[0] ?? null

  const publishMutation = useMutation({
    mutationFn: (payload: QuickPublishPayload) => quickPublishProject(effectiveProjectId, payload),
    onSuccess: (result) => {
      message.success('发布成功，H5 访问地址已生成')
      void queryClient.invalidateQueries({ queryKey: ['publish-releases', effectiveProjectId] })
      void queryClient.invalidateQueries({ queryKey: ['publish-amis-project-page', effectiveProjectId] })
      setActiveProjectId(effectiveProjectId)
      window.setTimeout(() => {
        const url = result.access_url || result.release.access_url
        if (url) {
          window.open(url, '_blank', 'noopener,noreferrer')
        }
      }, 300)
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '一键发布失败'))
    },
  })

  useEffect(() => {
    if (requestedProjectId <= 0 && effectiveProjectId > 0) {
      setSearchParams({ projectId: String(effectiveProjectId) }, { replace: true })
    }
  }, [effectiveProjectId, requestedProjectId, setSearchParams])

  useEffect(() => {
    if (effectiveProjectId > 0) {
      setActiveProjectId(effectiveProjectId)
    }
  }, [effectiveProjectId, setActiveProjectId])

  const handleCopy = async (value: string, label: string) => {
    await navigator.clipboard.writeText(value)
    message.success(label)
  }

  const columns: ProColumns<AppReleaseItem>[] = [
    {
      title: '发布名称',
      dataIndex: 'release_name',
      width: 220,
      ellipsis: true,
    },
    {
      title: '版本',
      dataIndex: 'source_version',
      width: 110,
      render: (_, record) => <Tag color="blue">{record.source_version}</Tag>,
    },
    {
      title: '环境',
      dataIndex: 'environment',
      width: 140,
    },
    {
      title: '访问地址',
      dataIndex: 'access_url',
      width: 320,
      ellipsis: true,
      copyable: true,
    },
    {
      title: '发布时间',
      dataIndex: 'created_at',
      width: 180,
      renderText: formatDateTime,
    },
    {
      title: '操作',
      valueType: 'option',
      width: 190,
      fixed: 'right',
      render: (_, record) => [
        <a key="open" onClick={() => window.open(record.access_url, '_blank', 'noopener,noreferrer')}>
          打开 H5
        </a>,
        <a key="copy" onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>
          复制地址
        </a>,
      ],
    },
  ]

  if (latestProjectQuery.isLoading && requestedProjectId <= 0 && !activeProjectId) {
    return <Skeleton active />
  }

  if (!effectiveProjectId) {
    return (
      <Empty description="当前还没有可发布的应用项目" image={Empty.PRESENTED_IMAGE_SIMPLE}>
        <Button type="primary" onClick={() => navigate('/ide/projects/new')}>
          新建应用项目
        </Button>
      </Empty>
    )
  }

  const projectPage = projectPageQuery.data
  const publishResult = publishMutation.data as QuickPublishResult | undefined
  const displayRelease = publishResult?.release ?? latestRelease
  const displayAccessURL = publishResult?.access_url ?? displayRelease?.access_url ?? ''
  const displayShareURL = publishResult?.share_url ?? displayRelease?.share_url ?? ''

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '当前项目', value: projectPage?.project.name ?? '加载中' }} />
        <StatisticCard statistic={{ title: '目标类型', value: projectPage?.project.target_type ?? '--' }} />
        <StatisticCard statistic={{ title: '低代码组件', value: projectPage?.component_count ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '最近保存', value: formatDateTime(projectPage?.last_saved_at) }} />
      </div>

      <ProCard
        title="一键发布"
        extra={
          <Space wrap>
            <Button icon={<EyeOutlined />} onClick={() => navigate(`/ide/preview?projectId=${effectiveProjectId}`)}>
              实时预览
            </Button>
            <Button icon={<ExportOutlined />} onClick={() => navigate(`/ide/editor?projectId=${effectiveProjectId}`)}>
              返回低代码编辑器
            </Button>
          </Space>
        }
      >
        <ProForm<PublishFormValues>
          key={`${effectiveProjectId}-${projectPage?.project.latest_version ?? ''}`}
          layout="horizontal"
          submitter={{
            searchConfig: {
              submitText: '发布并生成 H5',
              resetText: '重置',
            },
            render: (_, dom) => (
              <Space>
                {dom}
                <Button onClick={() => void releasesQuery.refetch()}>刷新发布记录</Button>
              </Space>
            ),
          }}
          initialValues={{
            version: nextVersionCode(projectPage?.project.latest_version),
            environment: 'production',
            summary: '低代码编辑器一键发布',
          }}
          onFinish={async (values) => {
            await publishMutation.mutateAsync({
              version: values.version,
              environment: values.environment,
              summary: values.summary,
              published_by: projectPage?.project.owner_name,
            })
            return true
          }}
        >
          <ProFormText
            name="version"
            label="版本号"
            placeholder="例如 v1.0.1"
            rules={[{ required: true, message: '请输入发布版本号' }]}
          />
          <ProFormSelect
            name="environment"
            label="发布环境"
            options={[
              { label: '开发环境 dev', value: 'dev' },
              { label: '预发环境 staging', value: 'staging' },
              { label: '生产环境 production', value: 'production' },
            ]}
            rules={[{ required: true, message: '请选择发布环境' }]}
          />
          <ProFormTextArea name="summary" label="发布说明" fieldProps={{ rows: 3 }} />
        </ProForm>
      </ProCard>

      <ProCard title="发布访问结果" split="vertical" gutter={16}>
        <ProCard colSpan="65%">
          {displayRelease ? (
            <Space direction="vertical" size={12} style={{ width: '100%' }}>
              <Typography.Text strong>{displayRelease.release_name}</Typography.Text>
              <Typography.Text copyable={{ text: displayAccessURL }}>
                访问地址：{displayAccessURL}
              </Typography.Text>
              <Typography.Text copyable={{ text: displayShareURL }}>
                分享链接：{displayShareURL}
              </Typography.Text>
              <Space wrap>
                <Button icon={<CopyOutlined />} onClick={() => void handleCopy(displayAccessURL, '访问地址已复制')}>
                  复制访问地址
                </Button>
                <Button icon={<CopyOutlined />} onClick={() => void handleCopy(displayShareURL, '分享链接已复制')}>
                  复制分享链接
                </Button>
                <Button type="primary" icon={<RocketOutlined />} onClick={() => window.open(displayAccessURL, '_blank', 'noopener,noreferrer')}>
                  打开 H5
                </Button>
              </Space>
            </Space>
          ) : (
            <Empty description="当前项目暂无发布记录" image={Empty.PRESENTED_IMAGE_SIMPLE} />
          )}
        </ProCard>
        <ProCard colSpan="35%">
          {displayAccessURL ? (
            <Space direction="vertical" align="center" style={{ width: '100%' }}>
              <QRCode value={displayAccessURL} size={176} />
              <Typography.Text type="secondary">扫码访问公开 H5</Typography.Text>
            </Space>
          ) : (
            <Empty description="发布后生成二维码" image={Empty.PRESENTED_IMAGE_SIMPLE} />
          )}
        </ProCard>
      </ProCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={releasesQuery.isLoading}
        dataSource={releasesQuery.data?.items ?? []}
        columns={columns}
        scroll={{ x: 1100 }}
        pagination={{ pageSize: 10 }}
      />
    </Space>
  )
}
