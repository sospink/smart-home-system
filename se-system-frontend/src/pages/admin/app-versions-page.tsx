import {
  ModalForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Empty, Space, Tag, Typography } from 'antd'
import { useEffect, useMemo, useState } from 'react'
import { useLocation } from 'react-router-dom'

import { getRequestErrorDescription } from '../../lib/request'
import { listProjects } from '../../services/projects'
import { compareProjectVersions, createProjectVersion, listProjectVersions, rollbackProjectVersion } from '../../services/project-versions'
import { useAuthStore } from '../../stores/auth-store'
import type { AppProjectItem, AppProjectVersionItem, AppProjectVersionPayload } from '../../types/api'

interface VersionFilters {
  projectId?: number
  keyword: string
  triggerType: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: VersionFilters = {
  keyword: '',
  triggerType: '',
}

export function AppVersionsPage() {
  const { message } = App.useApp()
  const location = useLocation()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)

  const [filters, setFilters] = useState<VersionFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createVisible, setCreateVisible] = useState(false)
  const [comparePair, setComparePair] = useState<[number, number] | null>(null)

  const projectsQuery = useQuery({
    queryKey: ['version-project-options'],
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
  })

  useEffect(() => {
    const projectId = (location.state as { projectId?: number } | null)?.projectId
    if (projectId) {
      setFilters((current) => ({ ...current, projectId }))
    }
  }, [location.state])

  const versionsQuery = useQuery({
    queryKey: ['app-project-versions', filters, pagination],
    queryFn: () =>
      filters.projectId
        ? listProjectVersions(filters.projectId, {
            page: pagination.current,
            pageSize: pagination.pageSize,
            keyword: filters.keyword,
            triggerType: filters.triggerType,
          })
        : Promise.resolve({ items: [], total: 0, page: 1, page_size: 10 }),
    enabled: Boolean(filters.projectId),
  })

  const compareQuery = useQuery({
    queryKey: ['app-project-versions-compare', filters.projectId, comparePair],
    queryFn: () =>
      filters.projectId && comparePair
        ? compareProjectVersions(filters.projectId, comparePair[0], comparePair[1])
        : Promise.reject(new Error('缺少版本对比参数')),
    enabled: Boolean(filters.projectId && comparePair),
  })

  const versionItems = versionsQuery.data?.items ?? []
  const currentVersion = versionItems.find((item) => item.is_current)
  const manualCount = versionItems.filter((item) => item.trigger_type === 'manual').length

  const createMutation = useMutation({
    mutationFn: ({ projectId, payload }: { projectId: number; payload: AppProjectVersionPayload }) =>
      createProjectVersion(projectId, payload),
    onSuccess: () => {
      message.success('创建项目版本成功')
      setCreateVisible(false)
      void queryClient.invalidateQueries({ queryKey: ['app-project-versions'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建项目版本失败'))
    },
  })

  const rollbackMutation = useMutation({
    mutationFn: ({ projectId, versionId }: { projectId: number; versionId: number }) => rollbackProjectVersion(projectId, versionId),
    onSuccess: () => {
      message.success('回滚版本成功')
      void queryClient.invalidateQueries({ queryKey: ['app-project-versions'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '回滚版本失败'))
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

  const compareVersion = compareQuery.data

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '版本总数', value: versionsQuery.data?.total ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '当前版本', value: currentVersion?.version_code ?? '-', description: currentVersion?.version_name ?? '请先选择项目' }} />
        <StatisticCard statistic={{ title: '手动版本', value: manualCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '回滚能力', value: filters.projectId ? '可执行' : '待选择项目' }} />
      </div>

      {projectsQuery.isError ? (
        <Alert showIcon type="error" message="应用项目选项加载失败" description={getRequestErrorDescription(projectsQuery.error, '当前无法获取应用项目列表，请稍后刷新重试。')} />
      ) : null}

      <ProCard title="版本管理页">
        <Typography.Text type="secondary">
          当前页面支持项目版本创建、版本历史查看、差异对比与回滚，便于在版本节点之间快速定位变更内容。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '版本筛选', resetText: '重置条件' } }}
          initialValues={{ projectId: filters.projectId, keyword: '', triggerType: '' }}
          onFinish={async (values) => {
            setFilters({
              projectId: values.projectId,
              keyword: values.keyword ?? '',
              triggerType: values.triggerType ?? '',
            })
            setPagination((current) => ({ ...current, current: 1 }))
            return true
          }}
        >
          <ProFormSelect name="projectId" label="应用项目" options={projectOptions} />
          <ProFormText name="keyword" label="关键字" placeholder="版本编码 / 名称 / 变更说明" />
          <ProFormSelect
            name="triggerType"
            label="触发方式"
            options={[
              { label: '手动', value: 'manual' },
              { label: '回滚', value: 'rollback' },
            ]}
          />
        </QueryFilter>
      </ProCard>

      <ProTable<AppProjectVersionItem>
        rowKey="id"
        search={false}
        options={false}
        loading={versionsQuery.isLoading}
        headerTitle="版本历史"
        dataSource={versionItems}
        toolBarRender={() => [
          <a key="create-version" onClick={() => setCreateVisible(true)}>新建版本</a>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: versionsQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: '版本编码',
            dataIndex: 'version_code',
            width: 140,
            render: (_, record) => (
              <Space>
                <Typography.Text strong>{record.version_code}</Typography.Text>
                {record.is_current ? <Tag color="green">当前版本</Tag> : null}
              </Space>
            ),
          },
          { title: '版本名称', dataIndex: 'version_name', width: 160 },
          { title: '变更说明', dataIndex: 'change_log', width: 220, ellipsis: true, render: (value) => value || '-' },
          { title: '触发方式', dataIndex: 'trigger_type', width: 120, render: (_, record) => <Tag>{record.trigger_type}</Tag> },
          { title: '创建人', dataIndex: 'created_by', width: 120 },
          { title: '模块 / 组件', width: 140, render: (_, record) => `${record.snapshot.module_count} / ${record.snapshot.component_count}` },
          { title: '创建时间', dataIndex: 'created_at', width: 180 },
          {
            title: '操作',
            key: 'option',
            width: 220,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <a
                  onClick={() => {
                    const peer = currentVersion && currentVersion.id !== record.id ? currentVersion.id : versionItems.find((item) => item.id !== record.id)?.id
                    if (!peer) {
                      message.warning('当前缺少可对比的版本')
                      return
                    }
                    setComparePair([record.id, peer])
                  }}
                >
                  对比
                </a>
                <a
                  onClick={() => {
                    if (!filters.projectId) {
                      return
                    }
                    void rollbackMutation.mutateAsync({ projectId: filters.projectId, versionId: record.id })
                  }}
                >
                  回滚
                </a>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="版本差异对比">
        {comparePair && compareVersion ? (
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text>
              当前对比：{compareVersion.left_version.version_code} ↔ {compareVersion.right_version.version_code}
            </Typography.Text>
            <ProTable
              rowKey="field"
              search={false}
              options={false}
              pagination={false}
              dataSource={compareVersion.differences}
              columns={[
                { title: '字段', dataIndex: 'label', width: 180 },
                { title: '左版本', dataIndex: 'left_value' },
                { title: '右版本', dataIndex: 'right_value' },
              ]}
            />
          </Space>
        ) : (
          <Empty description="请选择一条版本并点击“对比”查看差异" />
        )}
      </ProCard>

      <ModalForm<AppProjectVersionPayload>
        title="新建项目版本"
        open={createVisible}
        modalProps={{ destroyOnClose: true, onCancel: () => setCreateVisible(false) }}
        onFinish={async (values) => {
          if (!filters.projectId) {
            message.warning('请先选择应用项目')
            return false
          }
          await createMutation.mutateAsync({
            projectId: filters.projectId,
            payload: {
              ...values,
              created_by: currentUser?.display_name ?? currentUser?.username,
            },
          })
          return true
        }}
      >
        <ProFormText name="version_code" label="版本编码" rules={[{ required: true }]} />
        <ProFormText name="version_name" label="版本名称" rules={[{ required: true }]} />
        <ProFormTextArea name="change_log" label="变更说明" />
      </ModalForm>
    </Space>
  )
}
