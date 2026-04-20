import { CopyOutlined } from '@ant-design/icons'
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
import { Alert, App, Empty, QRCode, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import { getRequestErrorDescription } from '../../lib/request'
import { listPackages } from '../../services/packages'
import { listProjects } from '../../services/projects'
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

export function AppPublishPage() {
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)

  const [filters, setFilters] = useState<PublishFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createVisible, setCreateVisible] = useState(false)
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>()

  const projectsQuery = useQuery({
    queryKey: ['publish-project-options'],
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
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
  })

  const packagesQuery = useQuery({
    queryKey: ['publish-package-options', filters.projectId],
    queryFn: () => (filters.projectId ? listPackages({ page: 1, pageSize: 100, projectId: filters.projectId }) : Promise.resolve({ items: [], total: 0, page: 1, page_size: 100 })),
    enabled: Boolean(filters.projectId),
  })

  const releaseItems = releasesQuery.data?.items ?? []
  const selectedRelease = releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0] ?? null
  const cloudCount = releaseItems.filter((item) => item.publish_target === 'cloud').length
  const localCount = releaseItems.filter((item) => item.publish_target === 'local').length
  const successCount = releaseItems.filter((item) => item.status === 'success').length

  const createMutation = useMutation({
    mutationFn: (payload: AppReleasePayload) => createRelease(payload),
    onSuccess: () => {
      message.success('创建发布记录成功')
      setCreateVisible(false)
      void queryClient.invalidateQueries({ queryKey: ['app-releases'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建发布记录失败'))
    },
  })

  const projectOptions = useMemo(
    () =>
      (projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}｜${item.project_code}`,
        value: item.id,
      })),
    [projectsQuery.data?.items],
  )

  const packageOptions = useMemo(
    () =>
      (packagesQuery.data?.items ?? []).map((item: AppPackageItem) => ({
        label: `${item.package_name}｜${item.source_version}`,
        value: item.id,
      })),
    [packagesQuery.data?.items],
  )

  const handleCopy = async (value: string, messageText: string) => {
    try {
      await navigator.clipboard.writeText(value)
      message.success(messageText)
    } catch {
      message.error('复制失败，请重试')
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '发布总数', value: releasesQuery.data?.total ?? 0, suffix: '次' }} />
        <StatisticCard statistic={{ title: '云端发布', value: cloudCount, suffix: '次' }} />
        <StatisticCard statistic={{ title: '本地发布', value: localCount, suffix: '次' }} />
        <StatisticCard statistic={{ title: '成功发布', value: successCount, suffix: '次' }} />
      </div>

      {projectsQuery.isError ? (
        <Alert showIcon type="error" message="应用项目选项加载失败" description={getRequestErrorDescription(projectsQuery.error, '当前无法获取应用项目列表，请稍后刷新重试。')} />
      ) : null}

      <ProCard title="应用发布中心">
        <Typography.Text type="secondary">
          当前页面支持发布记录检索、创建新发布和访问入口查看，便于区分云端与本地发布结果。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '发布筛选', resetText: '重置条件' } }}
          onFinish={async (values) => {
            setFilters({
              projectId: values.projectId,
              status: values.status ?? '',
              publishTarget: values.publishTarget ?? '',
              keyword: values.keyword ?? '',
            })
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
        </QueryFilter>
      </ProCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={releasesQuery.isLoading}
        headerTitle="发布记录"
        dataSource={releaseItems}
        toolBarRender={() => [
          <a key="create-release" onClick={() => setCreateVisible(true)}>新建发布</a>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releasesQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          { title: '发布名称', dataIndex: 'release_name', width: 180 },
          { title: '所属项目', dataIndex: 'project_name', width: 160 },
          { title: '发布目标', dataIndex: 'publish_target', width: 100, render: (_, record) => <Tag>{record.publish_target}</Tag> },
          { title: '环境', dataIndex: 'environment', width: 140 },
          { title: '来源版本', dataIndex: 'source_version', width: 120 },
          { title: '包名称', dataIndex: 'package_name', width: 160 },
          { title: '状态', dataIndex: 'status', width: 100, render: (_, record) => <Tag color={record.status === 'success' ? 'success' : record.status === 'failed' ? 'error' : 'processing'}>{record.status}</Tag> },
          { title: '创建时间', dataIndex: 'created_at', width: 180 },
          {
            title: '操作',
            key: 'option',
            width: 260,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <a onClick={() => setSelectedReleaseId(record.id)}>查看入口</a>
                <a onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>复制访问地址</a>
                <a onClick={() => void handleCopy(record.share_url, '分享链接已复制')}>复制分享链接</a>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="访问入口">
        {selectedRelease ? (
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text strong>{selectedRelease.release_name}</Typography.Text>
            <Typography.Text type="secondary">扫码可直接访问当前发布结果，便于云端 / 本地发布后的现场核验。</Typography.Text>
            <QRCode value={selectedRelease.access_url || selectedRelease.share_url} />
            <Typography.Text>访问地址：{selectedRelease.access_url}</Typography.Text>
            <Typography.Text>分享链接：{selectedRelease.share_url}</Typography.Text>
            <Space>
              <a onClick={() => void handleCopy(selectedRelease.access_url, '访问地址已复制')}>
                <CopyOutlined /> 复制访问地址
              </a>
              <a onClick={() => void handleCopy(selectedRelease.share_url, '分享链接已复制')}>
                <CopyOutlined /> 复制分享链接
              </a>
            </Space>
          </Space>
        ) : (
          <Empty description="暂无可展示的发布入口" />
        )}
      </ProCard>

      <ModalForm<AppReleasePayload>
        title="新建发布"
        open={createVisible}
        modalProps={{ destroyOnClose: true, onCancel: () => setCreateVisible(false) }}
        onFinish={async (values) => {
          await createMutation.mutateAsync({
            ...values,
            published_by: currentUser?.display_name ?? currentUser?.username,
          })
          return true
        }}
      >
        <ProFormSelect name="project_id" label="所属项目" rules={[{ required: true }]} options={projectOptions} />
        <ProFormSelect name="package_id" label="打包记录" options={packageOptions} />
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
