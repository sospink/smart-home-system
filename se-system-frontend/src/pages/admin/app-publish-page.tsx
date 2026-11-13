import { CopyOutlined } from '@ant-design/icons'
import {
  ModalForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Empty, QRCode, Space, Tag, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'
import { useSearchParams } from 'react-router-dom'

import { StandardFilterCard } from '../../components/common/standard-filter-card'
import { copyTextToClipboard } from '../../lib/clipboard'
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { listPackages } from '../../services/packages'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
import { createRelease, listReleases } from '../../services/releases'
import { useAuthStore } from '../../stores/auth-store'
import type { AppPackageItem, AppProjectItem, AppReleaseItem, AppReleasePayload } from '../../types/api'

interface PublishFilters {
  projectId?: number
  status: string
  publishTarget: string
  keyword: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: PublishFilters = {
  status: '',
  publishTarget: '',
  keyword: '',
}

function renderReleaseStatus(status: AppReleaseItem['status']) {
  const statusMeta = {
    publishing: { color: 'processing', label: '发布中' },
    success: { color: 'success', label: '成功' },
    failed: { color: 'error', label: '失败' },
  } as const
  const meta = statusMeta[status]

  return <Tag color={meta.color}>{meta.label}</Tag>
}

function renderPublishTarget(target: AppReleaseItem['publish_target']) {
  return <Tag color={target === 'local' ? 'gold' : 'blue'}>{target === 'local' ? '本地部署' : '云端部署'}</Tag>
}

function formatDateTime(value?: string | null) {
  if (!value) {
    return '-'
  }

  return new Intl.DateTimeFormat('zh-CN', {
    hour12: false,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(value))
}

export function AppPublishPage() {
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)
  const requestedProjectId = Number(searchParams.get('projectId'))
  const [initialProjectId] = useState(() => Number.isSafeInteger(requestedProjectId) && requestedProjectId > 0 ? requestedProjectId : undefined)
  const filterInitialValues = useMemo(() => ({ ...initialFilters, projectId: initialProjectId }), [initialProjectId])

  const [filters, setFilters] = useState<PublishFilters>({ ...initialFilters, projectId: initialProjectId })
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createRecoveryAt, setCreateRecoveryAt] = useState<number | null | undefined>()
  const [createProjectId, setCreateProjectId] = useState<number>()
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>()
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const createVisible = platformReachable && createRecoveryAt !== undefined && createRecoveryAt === connectivity.lastRecoveredAt

  const projectsQuery = useQuery({
    queryKey: getProjectOptionsQueryKey(tenantCode),
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
    enabled: platformReachable,
    staleTime: projectOptionsStaleTime,
  })

  const releasesQuery = useQuery({
    queryKey: ['app-releases', filters, pagination],
    queryFn: () =>
      listReleases({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        status: filters.status,
        publishTarget: filters.publishTarget,
        keyword: filters.keyword,
      }),
    enabled: platformReachable,
  })

  const packagesQuery = useQuery({
    queryKey: ['publish-package-options', createProjectId],
    queryFn: () => (createProjectId ? listPackages({ page: 1, pageSize: 100, projectId: createProjectId }) : Promise.resolve({ items: [], total: 0, page: 1, page_size: 100 })),
    enabled: platformReachable && Boolean(createProjectId),
  })

  const releaseQueryFresh = isPlatformQueryDataFresh(releasesQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const packageQueryFresh = isPlatformQueryDataFresh(packagesQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const releaseDataUnavailable = releasesQuery.isError || !platformReachable || !releaseQueryFresh
  const projectOptionsUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh
  const packageOptionsUnavailable = packagesQuery.isError || !platformReachable || (Boolean(createProjectId) && !packageQueryFresh)
  const releaseItems = releaseDataUnavailable ? [] : releasesQuery.data?.items ?? []
  const selectedRelease = releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0] ?? null
  const cloudCount = releaseItems.filter((item) => item.publish_target === 'cloud').length
  const localCount = releaseItems.filter((item) => item.publish_target === 'local').length
  const successCount = releaseItems.filter((item) => item.status === 'success').length
  const releaseStatsUnavailable = releaseDataUnavailable || !releasesQuery.data
  const createUnavailable = releaseStatsUnavailable || projectOptionsUnavailable || !projectsQuery.data

  const createMutation = useMutation({
    mutationFn: (payload: AppReleasePayload) => createRelease(payload),
    onSuccess: () => {
      message.success('创建发布记录成功')
      setCreateRecoveryAt(undefined)
      void queryClient.invalidateQueries({ queryKey: ['app-releases'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建发布记录失败'))
    },
  })

  const projectOptions = useMemo(
    () =>
      (projectOptionsUnavailable ? [] : projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}｜${item.project_code}`,
        value: item.id,
      })),
    [projectOptionsUnavailable, projectsQuery.data?.items],
  )

  const packageOptions = useMemo(
    () =>
      (packageOptionsUnavailable ? [] : packagesQuery.data?.items ?? []).filter((item: AppPackageItem) => item.status === 'success').map((item: AppPackageItem) => ({
        label: `${item.package_name}｜${item.source_version}`,
        value: item.id,
      })),
    [packageOptionsUnavailable, packagesQuery.data?.items],
  )

  const handleCopy = async (value: string, messageText: string) => {
    if (!value?.trim()) {
      message.warning('当前没有可复制的链接')
      return
    }

    try {
      const copied = await copyTextToClipboard(value)
      if (!copied) {
        message.error('复制失败，请检查浏览器剪贴板权限后重试')
        return
      }

      message.success(messageText)
    } catch {
      message.error('复制失败，请检查浏览器剪贴板权限后重试')
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '发布总数', value: releasesQuery.data?.total ?? 0, suffix: releaseStatsUnavailable ? undefined : '次', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页云端发布', value: cloudCount, suffix: releaseStatsUnavailable ? undefined : '次', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页本地发布', value: localCount, suffix: releaseStatsUnavailable ? undefined : '次', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页成功发布', value: successCount, suffix: releaseStatsUnavailable ? undefined : '次', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
      </div>

      {platformReachable && projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目选项加载失败"
          description={getRequestErrorDescription(projectsQuery.error, '当前无法获取应用项目列表，请稍后刷新重试。')}
          action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {platformReachable && releasesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用发布记录加载失败"
          description={getRequestErrorDescription(releasesQuery.error, '当前无法读取应用发布记录，请稍后重试。')}
          action={<Button onClick={() => void releasesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProCard title="应用发布中心">
        <Typography.Text type="secondary">
          支持发布记录检索、基于打包记录创建发布、访问入口查看和分享链接复制，发布结果会写入独立 H5 地址。
        </Typography.Text>
      </ProCard>

      <StandardFilterCard
        title="发布筛选"
        initialValues={filterInitialValues}
        onFinish={async (values) => {
            const projectId = values.projectId ? Number(values.projectId) : undefined
            setFilters({
              projectId,
              status: values.status ?? '',
              publishTarget: values.publishTarget ?? '',
              keyword: values.keyword ?? '',
            })
            const nextSearchParams = new URLSearchParams(searchParams)
            if (projectId) {
              nextSearchParams.set('projectId', String(projectId))
            } else {
              nextSearchParams.delete('projectId')
            }
            setSearchParams(nextSearchParams, { replace: true })
            setPagination((current) => ({ ...current, current: 1 }))
            return true
        }}
      >
          <ProFormSelect name="projectId" label="所属项目" options={projectOptions} />
          <ProFormSelect
            name="status"
            label="发布状态"
            options={[
              { label: '发布中', value: 'publishing' },
              { label: '成功', value: 'success' },
              { label: '失败', value: 'failed' },
            ]}
          />
          <ProFormSelect
            name="publishTarget"
            label="发布目标"
            options={[
              { label: '云端', value: 'cloud' },
              { label: '本地', value: 'local' },
            ]}
          />
          <ProFormText name="keyword" label="关键字" placeholder="发布名称 / 项目名称 / 版本号" />
      </StandardFilterCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={platformReachable && (releasesQuery.isLoading || releasesQuery.isFetching)}
        locale={{ emptyText: releaseDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '暂无应用发布记录' }}
        headerTitle="发布记录"
        dataSource={releaseItems}
        toolBarRender={() => [
          <Button
            key="create-release"
            type="primary"
            disabled={createUnavailable}
            onClick={() => {
              setCreateProjectId(filters.projectId)
              setCreateRecoveryAt(connectivity.lastRecoveredAt)
            }}
          >
            新建发布
          </Button>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releaseDataUnavailable ? 0 : releasesQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          { title: '发布名称', dataIndex: 'release_name', width: 180 },
          { title: '所属项目', dataIndex: 'project_name', width: 160 },
          { title: '发布目标', dataIndex: 'publish_target', width: 120, render: (_, record) => renderPublishTarget(record.publish_target) },
          { title: '环境', dataIndex: 'environment', width: 140 },
          { title: '来源版本', dataIndex: 'source_version', width: 120 },
          { title: '包名称', dataIndex: 'package_name', width: 160 },
          { title: '状态', dataIndex: 'status', width: 100, render: (_, record) => renderReleaseStatus(record.status) },
          { title: '创建时间', dataIndex: 'created_at', width: 180, render: (_, record) => formatDateTime(record.created_at) },
          {
            title: '操作',
            key: 'option',
            width: 260,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <Button size="small" disabled={releaseDataUnavailable} onClick={() => setSelectedReleaseId(record.id)}>{record.status === 'success' ? '查看入口' : '查看状态'}</Button>
                <Button size="small" type="primary" disabled={releaseDataUnavailable || record.status !== 'success'} onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>复制访问地址</Button>
                <Button size="small" disabled={releaseDataUnavailable || record.status !== 'success'} onClick={() => void handleCopy(record.share_url, '分享链接已复制')}>复制分享链接</Button>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="访问入口">
        {selectedRelease?.status === 'success' ? (
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text strong>{selectedRelease.release_name}</Typography.Text>
            <Typography.Text type="secondary">扫码可直接访问当前发布结果，便于云端 / 本地发布后的现场核验。</Typography.Text>
            <QRCode value={selectedRelease.access_url || selectedRelease.share_url} />
            <Typography.Text>访问地址：{selectedRelease.access_url}</Typography.Text>
            <Typography.Text>分享链接：{selectedRelease.share_url}</Typography.Text>
            <Space>
              <Button icon={<CopyOutlined />} disabled={releaseDataUnavailable} onClick={() => void handleCopy(selectedRelease.access_url, '访问地址已复制')}>复制访问地址</Button>
              <Button icon={<CopyOutlined />} disabled={releaseDataUnavailable} onClick={() => void handleCopy(selectedRelease.share_url, '分享链接已复制')}>复制分享链接</Button>
            </Space>
          </Space>
        ) : selectedRelease ? (
          <Empty description={selectedRelease.status === 'failed' ? '本次发布失败，未生成访问入口。' : '当前发布仍在处理中，访问入口暂不可用。'} />
        ) : (
          <Empty description="暂无可展示的发布入口" />
        )}
      </ProCard>

      <ModalForm<AppReleasePayload>
        title="新建发布"
        open={createVisible}
        initialValues={{ project_id: createProjectId, publish_target: 'cloud', environment: '生产环境' }}
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateRecoveryAt(undefined) }}
        submitter={{ submitButtonProps: { disabled: createUnavailable || packageOptionsUnavailable } }}
        onFinish={async (values) => {
          if (createUnavailable || packageOptionsUnavailable) {
            message.error('平台服务暂不可用，当前不能创建发布记录')
            return false
          }
          await createMutation.mutateAsync(values)
          return true
        }}
      >
        {platformReachable && packagesQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="应用打包选项加载失败"
            description={getRequestErrorDescription(packagesQuery.error, '当前无法获取打包成功的记录，请稍后重试。')}
            action={<Button onClick={() => void packagesQuery.refetch()}>重新加载</Button>}
          />
        ) : null}
        <ProFormSelect
          name="project_id"
          label="所属项目"
          rules={[{ required: true }]}
          options={projectOptions}
          fieldProps={{ onChange: (value) => setCreateProjectId(Number(value)) }}
        />
        <ProFormSelect
          name="package_id"
          label="打包记录"
          rules={[{ required: true, message: '请选择可发布的打包记录' }]}
          options={packageOptions}
          disabled={!createProjectId}
          extra={createProjectId && packageOptions.length === 0 ? '当前项目暂无打包成功的记录，请先完成应用打包。' : '仅显示打包成功的记录，发布将读取所选包关联的版本快照。'}
        />
        <ProFormSelect
          name="publish_target"
          label="发布目标"
          initialValue="cloud"
          options={[
            { label: '云端', value: 'cloud' },
            { label: '本地', value: 'local' },
          ]}
        />
        <ProFormText name="environment" label="发布环境" initialValue="生产环境" />
        <ProFormText name="summary" label="发布说明" />
      </ModalForm>
    </Space>
  )
}
