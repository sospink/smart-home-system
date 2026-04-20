import { CopyOutlined, LinkOutlined, QrcodeOutlined, ShareAltOutlined } from '@ant-design/icons'
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { App, Button, Empty, QRCode, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { HorizontalText } from '../../components/common/horizontal-text'
import { getRequestErrorDescription } from '../../lib/request'
import { listProjects } from '../../services/projects'
import { listReleases } from '../../services/releases'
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

export function AppSharePage() {
  const { message } = App.useApp()
  const [searchParams] = useSearchParams()
  const [filters, setFilters] = useState<ShareFilters>({
    ...initialFilters,
    projectId: searchParams.get('projectId') ? Number(searchParams.get('projectId')) : undefined,
  })
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 8 })
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>()

  const projectsQuery = useQuery({
    queryKey: ['share-project-options'],
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
  })

  const releasesQuery = useQuery({
    queryKey: ['app-share-releases', filters, pagination],
    queryFn: () =>
      listReleases({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        publishTarget: filters.publishTarget,
        keyword: filters.keyword,
      }),
  })

  const releaseItems = releasesQuery.data?.items ?? []
  const selectedRelease = releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0] ?? null
  const shareEnabledCount = releaseItems.filter((item) => item.status === 'success').length
  const projectCount = new Set(releaseItems.map((item) => item.project_id)).size

  const projectOptions = useMemo(
    () =>
      (projectsQuery.data?.items ?? []).map((project: AppProjectItem) => ({
        label: `${project.name}（${project.project_code}）`,
        value: project.id,
      })),
    [projectsQuery.data?.items],
  )

  const handleCopy = async (value: string, successText: string) => {
    try {
      await navigator.clipboard.writeText(value)
      message.success(successText)
    } catch {
      message.error('复制失败，请重试')
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '分享记录', value: releasesQuery.data?.total ?? 0, suffix: '条' }} />
        <StatisticCard statistic={{ title: '当前可分享', value: shareEnabledCount, suffix: '条' }} />
        <StatisticCard statistic={{ title: '覆盖项目', value: projectCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '分享方式', value: '链接 + 二维码' }} />
      </div>

      <ProCard title="应用分享中心">
        <Typography.Text type="secondary">
          当前页面基于真实发布记录提供访问地址、分享链接与二维码展示，便于选择具体发布结果进行分享。
        </Typography.Text>
      </ProCard>

      {projectsQuery.isError ? (
        <ProCard>
          <Typography.Text type="danger">{getRequestErrorDescription(projectsQuery.error, '应用项目选项加载失败')}</Typography.Text>
        </ProCard>
      ) : null}

      {releasesQuery.isError ? (
        <ProCard>
          <Typography.Text type="danger">{getRequestErrorDescription(releasesQuery.error, '应用分享记录加载失败')}</Typography.Text>
        </ProCard>
      ) : null}

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '分享筛选', resetText: '重置条件' } }}
          initialValues={filters}
          onFinish={async (values) => {
            setFilters({
              projectId: values.projectId ? Number(values.projectId) : undefined,
              publishTarget: values.publishTarget ?? '',
              keyword: values.keyword ?? '',
            })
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
        </QueryFilter>
      </ProCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={releasesQuery.isLoading}
        headerTitle="分享记录"
        dataSource={releaseItems}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        onRow={(record) => ({ onClick: () => setSelectedReleaseId(record.id) })}
        locale={{ emptyText: releasesQuery.isLoading ? '分享记录加载中' : '当前筛选条件下暂无可分享记录。' }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releasesQuery.data?.total ?? 0,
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
          { title: '状态', dataIndex: 'status', width: 100, render: (_, record) => <Tag color={record.status === 'success' ? 'success' : record.status === 'failed' ? 'error' : 'processing'}>{record.status}</Tag> },
          {
            title: '操作',
            key: 'actions',
            width: 260,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <a onClick={() => void handleCopy(record.share_url, '分享链接已复制')}>复制分享链接</a>
                <a onClick={() => void handleCopy(record.access_url, '访问地址已复制')}>复制访问地址</a>
                <a onClick={() => setSelectedReleaseId(record.id)}>查看详情</a>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="分享预览" extra={<Space size={8} wrap><Tag icon={<LinkOutlined />}>链接分享</Tag><Tag icon={<QrcodeOutlined />}>二维码预览</Tag><Tag icon={<ShareAltOutlined />}>发布结果复用</Tag></Space>}>
        {!selectedRelease ? (
          <Empty description="请选择一条分享记录生成预览" />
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
                  <Button icon={<CopyOutlined />} onClick={() => void handleCopy(selectedRelease.share_url, '分享链接已复制')}>复制分享链接</Button>
                  <Button icon={<CopyOutlined />} onClick={() => void handleCopy(selectedRelease.access_url, '访问地址已复制')}>复制访问地址</Button>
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
