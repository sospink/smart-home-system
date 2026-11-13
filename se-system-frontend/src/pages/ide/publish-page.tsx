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
  type ProColumns,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Empty, QRCode, Skeleton, Space, Tag, Typography } from 'antd'
import { useEffect, useMemo, useSyncExternalStore } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'

import { LowCodeWorkflowStatus } from '../../components/common/low-code-workflow-status'
import { copyTextToClipboard } from '../../lib/clipboard'
import { chooseExternalNavigation } from '../../lib/external-navigation'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { getAmisProjectPage } from '../../services/amis'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
import { listReleases, quickPublishProject } from '../../services/releases'
import { useActiveProjectStore } from '../../stores/active-project-store'
import { useAuthStore } from '../../stores/auth-store'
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
  const { message, modal } = App.useApp()
  const navigate = useNavigate()
  const params = useParams()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const requestedProjectId = Number(searchParams.get('projectId') ?? params.projectId ?? '0')
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId)
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId)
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

  const effectiveProjectId = useMemo(() => {
    const projects = platformReachable && !projectsQuery.isError ? projectsQuery.data?.items ?? [] : []
    if (requestedProjectId > 0 && projects.some((project) => project.id === requestedProjectId)) {
      return requestedProjectId
    }
    if (activeProjectId && projects.some((project) => project.id === activeProjectId)) {
      return activeProjectId
    }
    return projects[0]?.id ?? 0
  }, [activeProjectId, platformReachable, projectsQuery.data?.items, projectsQuery.isError, requestedProjectId])

  const projectPageQuery = useQuery({
    queryKey: ['publish-amis-project-page', effectiveProjectId],
    queryFn: () => getAmisProjectPage(effectiveProjectId),
    enabled: platformReachable && effectiveProjectId > 0,
  })

  const releasesQuery = useQuery({
    queryKey: ['publish-releases', effectiveProjectId],
    queryFn: () => listReleases({ page: 1, pageSize: 20, projectId: effectiveProjectId }),
    enabled: platformReachable && effectiveProjectId > 0 && projectPageQuery.isSuccess && Boolean(projectPageQuery.data),
  })

  const latestRelease = releasesQuery.data?.items?.[0] ?? null

  const publishMutation = useMutation({
    mutationFn: (payload: QuickPublishPayload) => {
      if (!platformReachable) {
        throw new Error('平台服务暂不可达，当前无法发布应用')
      }
      return quickPublishProject(effectiveProjectId, payload)
    },
    onSuccess: () => {
      message.success('发布成功，H5 访问地址已生成')
      void queryClient.invalidateQueries({ queryKey: ['publish-releases', effectiveProjectId] })
      void queryClient.invalidateQueries({ queryKey: ['publish-amis-project-page', effectiveProjectId] })
      setActiveProjectId(effectiveProjectId)
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '一键发布失败'))
    },
  })

  useEffect(() => {
    if (!projectsQuery.isLoading && effectiveProjectId > 0 && requestedProjectId !== effectiveProjectId) {
      setSearchParams({ projectId: String(effectiveProjectId) }, { replace: true })
    }
  }, [effectiveProjectId, projectsQuery.isLoading, requestedProjectId, setSearchParams])

  useEffect(() => {
    if (effectiveProjectId > 0) {
      setActiveProjectId(effectiveProjectId)
    }
  }, [effectiveProjectId, setActiveProjectId])

  const handleCopy = async (value: string, label: string) => {
    const copied = await copyTextToClipboard(value)
    if (copied) {
      message.success(label)
      return
    }

    message.error('复制失败，请手动选择链接')
  }

  const handleOpenURL = (url: string) => {
    chooseExternalNavigation(modal, url, '已发布 H5')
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
        <a key="open" onClick={() => handleOpenURL(record.access_url)}>
          打开 H5
        </a>,
        <a key="copy" onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>
          复制地址
        </a>,
      ],
    },
  ]

  if (!platformReachable) {
    return (
      <Alert
        showIcon
        type="warning"
        message="平台服务暂不可达"
        description="发布配置、历史记录和访问地址已暂停展示，服务恢复后会自动重新加载。"
      />
    )
  }

  if (projectsQuery.isLoading) {
    return <Skeleton active />
  }

  if (projectsQuery.isError) {
    return (
      <Alert
        showIcon
        type="error"
        message="应用项目加载失败"
        description={getRequestErrorDescription(projectsQuery.error, '当前无法读取可发布的应用项目')}
        action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
      />
    )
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

  if (projectPageQuery.isError || (projectPageQuery.isSuccess && !projectPageQuery.data)) {
    return (
      <Empty
        description={getRequestErrorDescription(projectPageQuery.error, '当前项目读取失败，请重新加载')}
        image={Empty.PRESENTED_IMAGE_SIMPLE}
      >
        <Space>
          <Button type="primary" onClick={() => void projectPageQuery.refetch()}>
            重新加载
          </Button>
          <Button onClick={() => navigate('/admin/apps/projects')}>打开应用项目管理</Button>
        </Space>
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
      <LowCodeWorkflowStatus
        current="publish"
        projectPage={projectPage}
        projectId={effectiveProjectId}
        loading={projectPageQuery.isLoading}
      />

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
            if (!platformReachable) {
              message.warning('平台服务暂不可达，当前无法发布应用')
              return false
            }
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
                <Button type="primary" icon={<RocketOutlined />} onClick={() => handleOpenURL(displayAccessURL)}>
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
