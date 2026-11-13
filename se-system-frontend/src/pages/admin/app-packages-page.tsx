import { DownloadOutlined } from '@ant-design/icons'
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
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { listPackages, createPackage, downloadPackage } from '../../services/packages'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
import { listProjectVersions } from '../../services/project-versions'
import { useAuthStore } from '../../stores/auth-store'
import type { AppPackageItem, AppPackagePayload, AppProjectItem, AppProjectVersionItem } from '../../types/api'

interface PackageFilters {
  projectId?: number
  status: string
  keyword: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: PackageFilters = {
  status: '',
  keyword: '',
}

function renderPackageStatus(status: AppPackageItem['status']) {
  const statusMeta = {
    packing: { color: 'processing', label: '打包中' },
    success: { color: 'success', label: '成功' },
    failed: { color: 'error', label: '失败' },
  } as const
  const meta = statusMeta[status]

  return <Tag color={meta.color}>{meta.label}</Tag>
}

export function AppPackagesPage() {
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)
  const requestedProjectId = Number(searchParams.get('projectId'))
  const [initialProjectId] = useState(() => Number.isSafeInteger(requestedProjectId) && requestedProjectId > 0 ? requestedProjectId : undefined)
  const filterInitialValues = useMemo(() => ({ ...initialFilters, projectId: initialProjectId }), [initialProjectId])
  const [filters, setFilters] = useState<PackageFilters>({ ...initialFilters, projectId: initialProjectId })
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createRecoveryAt, setCreateRecoveryAt] = useState<number | null | undefined>()
  const [createProjectId, setCreateProjectId] = useState<number>()
  const [selectedPackageId, setSelectedPackageId] = useState<number>()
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

  const packagesQuery = useQuery({
    queryKey: ['app-packages', filters, pagination],
    queryFn: () =>
      listPackages({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        status: filters.status,
        keyword: filters.keyword,
      }),
    enabled: platformReachable,
  })

  const versionsQuery = useQuery({
    queryKey: ['package-version-options', createProjectId],
    queryFn: () => (createProjectId ? listProjectVersions(createProjectId, { page: 1, pageSize: 100 }) : Promise.resolve({ items: [], total: 0, page: 1, page_size: 100 })),
    enabled: platformReachable && Boolean(createProjectId),
  })

  const packageQueryFresh = isPlatformQueryDataFresh(packagesQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const versionQueryFresh = isPlatformQueryDataFresh(versionsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const packageDataUnavailable = packagesQuery.isError || !platformReachable || !packageQueryFresh
  const projectOptionsUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh
  const versionOptionsUnavailable = versionsQuery.isError || !platformReachable || (Boolean(createProjectId) && !versionQueryFresh)
  const packageItems = packageDataUnavailable ? [] : packagesQuery.data?.items ?? []
  const selectedPackage = packageItems.find((item) => item.id === selectedPackageId) ?? packageItems[0] ?? null
  const successCount = packageItems.filter((item) => item.status === 'success').length
  const totalDownloads = packageItems.reduce((sum, item) => sum + item.download_count, 0)
  const packageStatsUnavailable = packageDataUnavailable || !packagesQuery.data
  const createUnavailable = packageStatsUnavailable || projectOptionsUnavailable || !projectsQuery.data

  const createMutation = useMutation({
    mutationFn: (payload: AppPackagePayload) => createPackage(payload),
    onSuccess: () => {
      message.success('创建应用打包成功')
      setCreateRecoveryAt(undefined)
      void queryClient.invalidateQueries({ queryKey: ['app-packages'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建应用打包失败'))
    },
  })

  const handleDownload = async (record: AppPackageItem) => {
    if (packageDataUnavailable) {
      message.warning('平台服务暂不可用，当前不能下载应用打包')
      return
    }

    if (record.status !== 'success') {
      message.warning('仅打包成功的记录可以下载')
      return
    }

    try {
      const response = await downloadPackage(record.package_code)
      const contentDisposition = response.headers['content-disposition'] as string | undefined
      const matchedFileName = contentDisposition?.match(/filename="(.+)"/)?.[1]
      const fileName = matchedFileName || record.artifact_name
      const blobUrl = window.URL.createObjectURL(response.data)
      const link = document.createElement('a')
      link.href = blobUrl
      link.download = fileName
      link.click()
      window.URL.revokeObjectURL(blobUrl)
      message.success('下载压缩包成功')
      void queryClient.invalidateQueries({ queryKey: ['app-packages'] })
    } catch (error) {
      message.error(getRequestErrorDescription(error, '下载压缩包失败'))
    }
  }

  const projectOptions = useMemo(
    () =>
      (projectOptionsUnavailable ? [] : projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}｜${item.project_code}`,
        value: item.id,
      })),
    [projectOptionsUnavailable, projectsQuery.data?.items],
  )

  const versionOptions = useMemo(
    () =>
      (versionOptionsUnavailable ? [] : versionsQuery.data?.items ?? []).map((item: AppProjectVersionItem) => ({
        label: `${item.version_code}｜${item.version_name}`,
        value: item.id,
      })),
    [versionOptionsUnavailable, versionsQuery.data?.items],
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '打包总数', value: packagesQuery.data?.total ?? 0, suffix: packageStatsUnavailable ? undefined : '次', formatter: packageStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页成功打包', value: successCount, suffix: packageStatsUnavailable ? undefined : '次', formatter: packageStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前目标类型', value: selectedPackage?.target_type ?? '-', formatter: packageStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页下载次数', value: totalDownloads, suffix: packageStatsUnavailable ? undefined : '次', formatter: packageStatsUnavailable ? () => '-' : undefined }} />
      </div>

      {platformReachable && packagesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用打包记录加载失败"
          description={getRequestErrorDescription(packagesQuery.error, '当前无法读取应用打包记录，请稍后重试。')}
          action={<Button onClick={() => void packagesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {platformReachable && projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目选项加载失败"
          description={getRequestErrorDescription(projectsQuery.error, '当前无法获取应用项目列表，请稍后重试。')}
          action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProCard title="打包结果预览区">
        <Typography.Text type="secondary">
          支持打包记录检索、创建真实 H5 压缩包、下载产物和二维码查看，打包会绑定项目版本快照。
        </Typography.Text>
      </ProCard>

      <StandardFilterCard
        title="打包筛选"
        initialValues={filterInitialValues}
        onFinish={async (values) => {
            const projectId = values.projectId ? Number(values.projectId) : undefined
            setFilters({
              projectId,
              status: values.status ?? '',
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
            label="打包状态"
            options={[
              { label: '打包中', value: 'packing' },
              { label: '成功', value: 'success' },
              { label: '失败', value: 'failed' },
            ]}
          />
          <ProFormText name="keyword" label="关键字" placeholder="打包名称 / 包编码 / 文件名" />
      </StandardFilterCard>

      <ProTable<AppPackageItem>
        rowKey="id"
        search={false}
        options={false}
        loading={platformReachable && (packagesQuery.isLoading || packagesQuery.isFetching)}
        locale={{ emptyText: packageDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '暂无应用打包记录' }}
        headerTitle="打包记录"
        dataSource={packageItems}
        toolBarRender={() => [
          <Button
            key="create-package"
            type="primary"
            disabled={createUnavailable}
            onClick={() => {
              setCreateProjectId(filters.projectId)
              setCreateRecoveryAt(connectivity.lastRecoveredAt)
            }}
          >
            创建应用打包
          </Button>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: packageDataUnavailable ? 0 : packagesQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          { title: '打包名称', dataIndex: 'package_name', width: 180 },
          { title: '包编码', dataIndex: 'package_code', width: 180 },
          { title: '所属项目', dataIndex: 'project_name', width: 160 },
          { title: '来源版本', dataIndex: 'source_version', width: 120 },
          { title: '目标类型', dataIndex: 'target_type', width: 100, render: (_, record) => <Tag>{record.target_type}</Tag> },
          { title: '状态', dataIndex: 'status', width: 100, render: (_, record) => renderPackageStatus(record.status) },
          { title: '产物文件', dataIndex: 'artifact_name', width: 180 },
          { title: '下载次数', dataIndex: 'download_count', width: 100 },
          {
            title: '操作',
            key: 'option',
            width: 220,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <Button size="small" disabled={packageDataUnavailable} onClick={() => setSelectedPackageId(record.id)}>查看产物</Button>
                <Button size="small" type="primary" icon={<DownloadOutlined />} disabled={packageDataUnavailable || record.status !== 'success'} onClick={() => void handleDownload(record)}>下载</Button>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="打包产物">
        {selectedPackage ? (
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text strong>{selectedPackage.package_name}</Typography.Text>
            {selectedPackage.status === 'success' && (selectedPackage.qr_content || selectedPackage.preview_url) ? (
              <>
                <Typography.Text type="secondary">当前打包产物已关联真实发布页，可扫码访问。</Typography.Text>
                <QRCode value={selectedPackage.qr_content || selectedPackage.preview_url} />
              </>
            ) : selectedPackage.status === 'success' ? (
              <Typography.Text type="secondary">当前产物尚未发布，完成发布后才会生成可访问二维码。</Typography.Text>
            ) : (
              <Typography.Text type={selectedPackage.status === 'failed' ? 'danger' : 'secondary'}>
                {selectedPackage.status === 'failed' ? '本次打包失败，未生成可下载产物。' : '当前仍在打包处理中，产物暂不可下载。'}
              </Typography.Text>
            )}
            <Button type="primary" icon={<DownloadOutlined />} disabled={packageDataUnavailable || selectedPackage.status !== 'success'} onClick={() => void handleDownload(selectedPackage)}>
              下载压缩包
            </Button>
          </Space>
        ) : (
          <Empty description="请选择一条打包记录" />
        )}
      </ProCard>

      <ModalForm<AppPackagePayload>
        title="创建应用打包"
        open={createVisible}
        initialValues={{ project_id: createProjectId, target_type: 'H5' }}
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateRecoveryAt(undefined) }}
        submitter={{ submitButtonProps: { disabled: createUnavailable || versionOptionsUnavailable } }}
        onFinish={async (values) => {
          if (createUnavailable || versionOptionsUnavailable) {
            message.error('平台服务暂不可用，当前不能创建应用打包')
            return false
          }
          await createMutation.mutateAsync(values)
          return true
        }}
      >
        {platformReachable && versionsQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="项目版本选项加载失败"
            description={getRequestErrorDescription(versionsQuery.error, '当前无法获取项目版本，请稍后重试。')}
            action={<Button onClick={() => void versionsQuery.refetch()}>重新加载</Button>}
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
          name="version_id"
          label="来源版本"
          options={versionOptions}
          disabled={!createProjectId}
          extra={createProjectId && versionOptions.length === 0 ? '当前项目暂无可打包版本，请先在版本控制页创建版本。' : '不选择时默认使用项目当前版本。'}
        />
        <ProFormSelect
          name="target_type"
          label="目标类型"
          initialValue="H5"
          options={[
            { label: 'Web', value: 'Web' },
            { label: 'H5', value: 'H5' },
          ]}
        />
        <ProFormText name="summary" label="打包说明" />
      </ModalForm>
    </Space>
  )
}
