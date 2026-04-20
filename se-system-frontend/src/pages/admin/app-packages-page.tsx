import { DownloadOutlined } from '@ant-design/icons'
import {
  ModalForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Empty, QRCode, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import { getRequestErrorDescription } from '../../lib/request'
import { listPackages, createPackage, downloadPackage } from '../../services/packages'
import { listProjects } from '../../services/projects'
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

export function AppPackagesPage() {
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)
  const [filters, setFilters] = useState<PackageFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createVisible, setCreateVisible] = useState(false)
  const [selectedPackageId, setSelectedPackageId] = useState<number>()

  const projectsQuery = useQuery({
    queryKey: ['package-project-options'],
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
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
  })

  const versionsQuery = useQuery({
    queryKey: ['package-version-options', filters.projectId],
    queryFn: () => (filters.projectId ? listProjectVersions(filters.projectId, { page: 1, pageSize: 100 }) : Promise.resolve({ items: [], total: 0, page: 1, page_size: 100 })),
    enabled: Boolean(filters.projectId),
  })

  const packageItems = packagesQuery.data?.items ?? []
  const selectedPackage = packageItems.find((item) => item.id === selectedPackageId) ?? packageItems[0] ?? null
  const successCount = packageItems.filter((item) => item.status === 'success').length
  const totalDownloads = packageItems.reduce((sum, item) => sum + item.download_count, 0)

  const createMutation = useMutation({
    mutationFn: (payload: AppPackagePayload) => createPackage(payload),
    onSuccess: () => {
      message.success('创建应用打包成功')
      setCreateVisible(false)
      void queryClient.invalidateQueries({ queryKey: ['app-packages'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建应用打包失败'))
    },
  })

  const handleDownload = async (record: AppPackageItem) => {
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
    } catch (error) {
      message.error(getRequestErrorDescription(error, '下载压缩包失败'))
    }
  }

  const projectOptions = useMemo(
    () =>
      (projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}｜${item.project_code}`,
        value: item.id,
      })),
    [projectsQuery.data?.items],
  )

  const versionOptions = useMemo(
    () =>
      (versionsQuery.data?.items ?? []).map((item: AppProjectVersionItem) => ({
        label: `${item.version_code}｜${item.version_name}`,
        value: item.id,
      })),
    [versionsQuery.data?.items],
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '打包总数', value: packagesQuery.data?.total ?? 0, suffix: '次' }} />
        <StatisticCard statistic={{ title: '成功打包', value: successCount, suffix: '次' }} />
        <StatisticCard statistic={{ title: '当前目标类型', value: selectedPackage?.target_type ?? 'H5' }} />
        <StatisticCard statistic={{ title: '累计下载', value: totalDownloads, suffix: '次' }} />
      </div>

      <ProCard title="打包结果预览区">
        <Typography.Text type="secondary">
          当前页面支持打包记录检索、创建新打包、下载产物以及二维码查看，便于快速验证 Web / H5 打包结果。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '打包筛选', resetText: '重置条件' } }}
          onFinish={async (values) => {
            setFilters({
              projectId: values.projectId,
              status: values.status ?? '',
              keyword: values.keyword ?? '',
            })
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
        </QueryFilter>
      </ProCard>

      <ProTable<AppPackageItem>
        rowKey="id"
        search={false}
        options={false}
        loading={packagesQuery.isLoading}
        headerTitle="打包记录"
        dataSource={packageItems}
        toolBarRender={() => [
          <a key="create-package" onClick={() => setCreateVisible(true)}>创建应用打包</a>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: packagesQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          { title: '打包名称', dataIndex: 'package_name', width: 180 },
          { title: '包编码', dataIndex: 'package_code', width: 180 },
          { title: '所属项目', dataIndex: 'project_name', width: 160 },
          { title: '来源版本', dataIndex: 'source_version', width: 120 },
          { title: '目标类型', dataIndex: 'target_type', width: 100, render: (_, record) => <Tag>{record.target_type}</Tag> },
          { title: '状态', dataIndex: 'status', width: 100, render: (_, record) => <Tag color={record.status === 'success' ? 'success' : record.status === 'failed' ? 'error' : 'processing'}>{record.status}</Tag> },
          { title: '产物文件', dataIndex: 'artifact_name', width: 180 },
          { title: '下载次数', dataIndex: 'download_count', width: 100 },
          {
            title: '操作',
            key: 'option',
            width: 220,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <a onClick={() => setSelectedPackageId(record.id)}>查看二维码</a>
                <a onClick={() => void handleDownload(record)}>下载</a>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="二维码与下载">
        {selectedPackage ? (
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text strong>{selectedPackage.package_name}</Typography.Text>
            <Typography.Text type="secondary">扫码可预览当前打包结果，便于现场查看 H5 发布包效果。</Typography.Text>
            <QRCode value={selectedPackage.qr_content || selectedPackage.preview_url} />
            <a onClick={() => void handleDownload(selectedPackage)}>
              <DownloadOutlined /> 下载压缩包
            </a>
          </Space>
        ) : (
          <Empty description="请选择一条打包记录" />
        )}
      </ProCard>

      <ModalForm<AppPackagePayload>
        title="创建应用打包"
        open={createVisible}
        modalProps={{ destroyOnClose: true, onCancel: () => setCreateVisible(false) }}
        onFinish={async (values) => {
          await createMutation.mutateAsync({
            ...values,
            created_by: currentUser?.display_name ?? currentUser?.username,
          })
          return true
        }}
      >
        <ProFormSelect name="project_id" label="所属项目" rules={[{ required: true }]} options={projectOptions} />
        <ProFormSelect name="version_id" label="来源版本" options={versionOptions} />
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
