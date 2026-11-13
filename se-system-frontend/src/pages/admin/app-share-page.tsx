import { CopyOutlined, LinkOutlined, QrcodeOutlined, ShareAltOutlined } from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, App, Button, Empty, QRCode, Space, Tag, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'
import { useSearchParams } from 'react-router-dom'

import { HorizontalText } from '../../components/common/horizontal-text'
import { StandardFilterCard } from '../../components/common/standard-filter-card'
import { copyTextToClipboard } from '../../lib/clipboard'
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
import { listReleases } from '../../services/releases'
import { useAuthStore } from '../../stores/auth-store'
import type { AppProjectItem, AppReleaseItem } from '../../types/api'

interface ShareFilters {
  projectId?: number
  publishTarget: string
  keyword: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: ShareFilters = {
  publishTarget: '',
  keyword: '',
}

function renderPublishTarget(target: AppReleaseItem['publish_target']) {
  return <Tag color={target === 'cloud' ? 'blue' : 'gold'}>{target === 'cloud' ? '云端部署' : '本地部署'}</Tag>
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

export function AppSharePage() {
  const { message } = App.useApp()
  const [searchParams, setSearchParams] = useSearchParams()
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)
  const requestedProjectId = Number(searchParams.get('projectId'))
  const [initialProjectId] = useState(() => Number.isSafeInteger(requestedProjectId) && requestedProjectId > 0 ? requestedProjectId : undefined)
  const filterInitialValues = useMemo(() => ({ ...initialFilters, projectId: initialProjectId }), [initialProjectId])
  const [filters, setFilters] = useState<ShareFilters>(filterInitialValues)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 8 })
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>()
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

  const releasesQuery = useQuery({
    queryKey: ['app-share-releases', filters, pagination],
    queryFn: () =>
      listReleases({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        status: 'success',
        publishTarget: filters.publishTarget,
        keyword: filters.keyword,
      }),
    enabled: platformReachable,
  })

  const releaseQueryFresh = isPlatformQueryDataFresh(releasesQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const releaseDataUnavailable = releasesQuery.isError || !platformReachable || !releaseQueryFresh
  const projectOptionsUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh
  const releaseItems = releaseDataUnavailable ? [] : releasesQuery.data?.items ?? []
  const selectedRelease = releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0] ?? null
  const shareEnabledCount = releaseItems.length
  const projectCount = new Set(releaseItems.map((item) => item.project_id)).size
  const releaseStatsUnavailable = releaseDataUnavailable || !releasesQuery.data

  const projectOptions = useMemo(
    () =>
      (projectOptionsUnavailable ? [] : projectsQuery.data?.items ?? []).map((project: AppProjectItem) => ({
        label: `${project.name}（${project.project_code}）`,
        value: project.id,
      })),
    [projectOptionsUnavailable, projectsQuery.data?.items],
  )

  const handleCopy = async (value: string, successText: string) => {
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

      message.success(successText)
    } catch {
      message.error('复制失败，请检查浏览器剪贴板权限后重试')
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '分享记录', value: releasesQuery.data?.total ?? 0, suffix: releaseStatsUnavailable ? undefined : '条', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页可分享', value: shareEnabledCount, suffix: releaseStatsUnavailable ? undefined : '条', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页覆盖项目', value: projectCount, suffix: releaseStatsUnavailable ? undefined : '个', formatter: releaseStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '分享方式', value: releaseStatsUnavailable ? '-' : '链接 + 二维码' }} />
      </div>

      <ProCard title="应用分享中心">
        <Typography.Text type="secondary">
          当前页面基于真实发布记录提供访问地址、分享链接与二维码展示，便于选择具体发布结果进行分享。
        </Typography.Text>
      </ProCard>

      {platformReachable && projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目选项加载失败"
          description={getRequestErrorDescription(projectsQuery.error, '当前无法获取应用项目列表，请稍后重试。')}
          action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {platformReachable && releasesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用分享记录加载失败"
          description={getRequestErrorDescription(releasesQuery.error, '当前无法读取应用分享记录，请稍后重试。')}
          action={<Button onClick={() => void releasesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <StandardFilterCard
        title="分享筛选"
        initialValues={filterInitialValues}
        onFinish={async (values) => {
            const projectId = values.projectId ? Number(values.projectId) : undefined
            setFilters({
              projectId,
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
          <ProFormSelect name="projectId" label="所属项目" options={projectOptions} placeholder="全部项目" />
          <ProFormSelect
            name="publishTarget"
            label="发布目标"
            options={[
              { label: '云端部署', value: 'cloud' },
              { label: '本地部署', value: 'local' },
            ]}
            placeholder="全部目标"
          />
          <ProFormText name="keyword" label="关键字" placeholder="发布名称 / 项目名称 / 分享链接" />
      </StandardFilterCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={platformReachable && (releasesQuery.isLoading || releasesQuery.isFetching)}
        headerTitle="分享记录"
        dataSource={releaseItems}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        onRow={(record) => ({ onClick: () => setSelectedReleaseId(record.id) })}
        locale={{ emptyText: releaseDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '当前筛选条件下暂无可分享记录。' }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releaseDataUnavailable ? 0 : releasesQuery.data?.total ?? 0,
          position: ['bottomRight'],
          showSizeChanger: true,
          onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
        }}
        columns={[
          {
            title: '发布名称',
            dataIndex: 'release_name',
            width: 180,
            render: (_, record) => (
              <Space>
                <Typography.Text strong>{record.release_name}</Typography.Text>
                {record.id === selectedRelease?.id ? <Tag color="blue">当前预览</Tag> : null}
              </Space>
            ),
          },
          { title: '所属项目', dataIndex: 'project_name', width: 160, render: (_, record) => <HorizontalText value={record.project_name} maxWidth={128} /> },
          { title: '发布目标', dataIndex: 'publish_target', width: 120, render: (_, record) => renderPublishTarget(record.publish_target) },
          { title: '分享链接', dataIndex: 'share_url', width: 300, render: (_, record) => <HorizontalText value={record.share_url} maxWidth={260} copyable /> },
          { title: '访问地址', dataIndex: 'access_url', width: 280, render: (_, record) => <HorizontalText value={record.access_url} maxWidth={240} copyable /> },
          { title: '状态', dataIndex: 'status', width: 100, render: () => <Tag color="success">可分享</Tag> },
          { title: '发布时间', dataIndex: 'created_at', width: 180, render: (_, record) => formatDateTime(record.created_at) },
          {
            title: '操作',
            key: 'actions',
            width: 260,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <Button size="small" type="primary" disabled={releaseDataUnavailable} onClick={() => void handleCopy(record.share_url, '分享链接已复制')}>复制分享链接</Button>
                <Button size="small" disabled={releaseDataUnavailable} onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>复制访问地址</Button>
                <Button size="small" disabled={releaseDataUnavailable} onClick={() => setSelectedReleaseId(record.id)}>查看详情</Button>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="分享预览" extra={<Space size={8} wrap><Tag icon={<LinkOutlined />}>链接分享</Tag><Tag icon={<QrcodeOutlined />}>二维码预览</Tag><Tag icon={<ShareAltOutlined />}>发布结果复用</Tag></Space>}>
        {!selectedRelease ? (
          <Empty description={releaseDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '请选择一条分享记录生成预览'} />
        ) : (
          <div className="package-preview">
            <div className="package-preview__meta">
              <Space direction="vertical" size={12} style={{ width: '100%' }}>
                <Typography.Title level={5} style={{ margin: 0 }}>{selectedRelease.release_name}</Typography.Title>
                <Typography.Text type="secondary">当前分享内容直接复用发布记录中的访问地址和分享链接，可用于复制发送或扫码预览。</Typography.Text>
                <Typography.Text>所属项目：{selectedRelease.project_name}</Typography.Text>
                <Typography.Text>访问地址：<HorizontalText value={selectedRelease.access_url} copyable maxWidth={520} /></Typography.Text>
                <Typography.Text>分享链接：<HorizontalText value={selectedRelease.share_url} copyable maxWidth={520} /></Typography.Text>
                <Space wrap>
                  <Button icon={<CopyOutlined />} disabled={releaseDataUnavailable} onClick={() => void handleCopy(selectedRelease.share_url, '分享链接已复制')}>复制分享链接</Button>
                  <Button icon={<CopyOutlined />} disabled={releaseDataUnavailable} onClick={() => void handleCopy(selectedRelease.access_url, '访问地址已复制')}>复制访问地址</Button>
                </Space>
              </Space>
            </div>
            <div className="package-preview__qrcode">
              <QRCode value={selectedRelease.share_url || selectedRelease.access_url} size={176} />
              <Typography.Text type="secondary">扫码可直接访问当前应用分享链接，便于现场验证分享效果。</Typography.Text>
            </div>
          </div>
        )}
      </ProCard>
    </Space>
  )
}
