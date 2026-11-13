import {
  ModalForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Empty, Popconfirm, Space, Tag, Typography } from 'antd'
import { useEffect, useMemo, useState, useSyncExternalStore } from 'react'
import { useLocation, useSearchParams } from 'react-router-dom'

import { StandardFilterCard } from '../../components/common/standard-filter-card'
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from '../../services/projects'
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

function renderTriggerType(triggerType: AppProjectVersionItem['trigger_type']) {
  return <Tag color={triggerType === 'rollback' ? 'gold' : 'blue'}>{triggerType === 'rollback' ? '回滚生成' : '手动创建'}</Tag>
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

export function AppVersionsPage() {
  const { message } = App.useApp()
  const location = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()
  const queryClient = useQueryClient()
  const tenantCode = useAuthStore((state) => state.user?.tenant_code)

  const [filters, setFilters] = useState<VersionFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createRecoveryAt, setCreateRecoveryAt] = useState<number | null | undefined>()
  const [comparePair, setComparePair] = useState<[number, number] | null>(null)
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

  useEffect(() => {
    const stateProjectId = (location.state as { projectId?: number } | null)?.projectId
    const queryProjectId = Number(searchParams.get('projectId'))
    const projectId = stateProjectId || (Number.isSafeInteger(queryProjectId) && queryProjectId > 0 ? queryProjectId : undefined)
    if (projectId) {
      if (!searchParams.has('projectId')) {
        setSearchParams({ projectId: String(projectId) }, { replace: true })
      }
      queueMicrotask(() => {
        setFilters((current) => ({ ...current, projectId }))
      })
    }
  }, [location.state, searchParams, setSearchParams])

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
    enabled: platformReachable && Boolean(filters.projectId),
  })

  const compareQuery = useQuery({
    queryKey: ['app-project-versions-compare', filters.projectId, comparePair],
    queryFn: () =>
      filters.projectId && comparePair
        ? compareProjectVersions(filters.projectId, comparePair[0], comparePair[1])
        : Promise.reject(new Error('缺少版本对比参数')),
    enabled: platformReachable && Boolean(filters.projectId && comparePair),
  })

  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const versionQueryFresh = isPlatformQueryDataFresh(versionsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const compareQueryFresh = isPlatformQueryDataFresh(compareQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const projectOptionsUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh
  const versionDataUnavailable = versionsQuery.isError || !platformReachable || (Boolean(filters.projectId) && !versionQueryFresh)
  const versionItems = versionDataUnavailable ? [] : versionsQuery.data?.items ?? []
  const currentVersion = versionItems.find((item) => item.is_current)
  const manualCount = versionItems.filter((item) => item.trigger_type === 'manual').length
  const platformUnavailable = !platformReachable
  const versionStatsUnavailable = versionDataUnavailable || !versionsQuery.data
  const versionActionsUnavailable = projectOptionsUnavailable || versionStatsUnavailable || !filters.projectId
  const versionFilterInitialValues = useMemo(
    () => ({ projectId: projectOptionsUnavailable ? undefined : filters.projectId, keyword: '', triggerType: '' }),
    [filters.projectId, projectOptionsUnavailable],
  )

  const createMutation = useMutation({
    mutationFn: ({ projectId, payload }: { projectId: number; payload: AppProjectVersionPayload }) =>
      createProjectVersion(projectId, payload),
    onSuccess: () => {
      message.success('创建项目版本成功')
      setCreateRecoveryAt(undefined)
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
      (projectOptionsUnavailable ? [] : projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}｜${item.project_code}`,
        value: item.id,
      })),
    [projectOptionsUnavailable, projectsQuery.data?.items],
  )

  const compareVersion = platformReachable && compareQueryFresh ? compareQuery.data : undefined

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '版本总数', value: versionsQuery.data?.total ?? 0, suffix: versionStatsUnavailable ? undefined : '个', formatter: versionStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前版本', value: versionStatsUnavailable ? '-' : currentVersion?.version_code ?? '-', description: versionDataUnavailable ? '平台服务暂不可达' : currentVersion?.version_name ?? '请先选择项目' }} />
        <StatisticCard statistic={{ title: '当前页手动版本', value: manualCount, suffix: versionStatsUnavailable ? undefined : '个', formatter: versionStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '回滚能力', value: versionStatsUnavailable ? '-' : filters.projectId ? '可执行' : '待选择项目' }} />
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

      <ProCard title="版本管理页">
        <Typography.Text type="secondary">
          支持项目版本创建、版本历史查看、差异对比与回滚，所有版本快照均按当前工作空间和项目归属校验。
        </Typography.Text>
      </ProCard>

      {!filters.projectId ? (
        <Alert
          showIcon
          type="info"
          message="请先选择应用项目"
          description="选择项目后即可查看版本历史、创建新版本、执行对比或回滚。"
        />
      ) : null}

      {platformReachable && versionsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="版本历史加载失败"
          description={getRequestErrorDescription(versionsQuery.error, '当前无法获取版本历史，请稍后刷新重试。')}
          action={<Button onClick={() => void versionsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {platformReachable && compareQuery.isError ? (
        <Alert showIcon type="error" message="版本差异加载失败" description={getRequestErrorDescription(compareQuery.error, '当前无法完成版本对比，请重新选择版本后重试。')} />
      ) : null}

      <StandardFilterCard
        key={`version-filter-${platformReachable && projectQueryFresh ? 'ready' : 'unavailable'}-${filters.projectId ?? 'none'}`}
        title="版本筛选"
        initialValues={versionFilterInitialValues}
        onFinish={async (values) => {
            const projectId = values.projectId ? Number(values.projectId) : undefined
            setFilters({
              projectId,
              keyword: values.keyword ?? '',
              triggerType: values.triggerType ?? '',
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
      </StandardFilterCard>

      <ProTable<AppProjectVersionItem>
        rowKey="id"
        search={false}
        options={false}
        loading={platformReachable && (versionsQuery.isLoading || versionsQuery.isFetching)}
        headerTitle="版本历史"
        dataSource={versionItems}
        toolBarRender={() => [
          <Button key="create-version" type="primary" disabled={versionActionsUnavailable} onClick={() => setCreateRecoveryAt(connectivity.lastRecoveredAt)}>
            新建版本
          </Button>,
        ]}
        locale={{ emptyText: versionDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : filters.projectId ? '当前项目暂无版本记录' : '请先选择应用项目后查看版本历史' }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: versionDataUnavailable ? 0 : versionsQuery.data?.total ?? 0,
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
          { title: '触发方式', dataIndex: 'trigger_type', width: 120, render: (_, record) => renderTriggerType(record.trigger_type) },
          { title: '创建人', dataIndex: 'created_by', width: 120 },
          { title: '模块 / 组件', width: 140, render: (_, record) => `${record.snapshot.module_count} / ${record.snapshot.component_count}` },
          { title: '创建时间', dataIndex: 'created_at', width: 180, render: (_, record) => formatDateTime(record.created_at) },
          {
            title: '操作',
            key: 'option',
            width: 220,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <Button
                  size="small"
                  disabled={versionDataUnavailable}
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
                </Button>
                <Popconfirm
                  title="确认回滚到该版本？"
                  description="回滚会把项目配置恢复到该版本快照，并更新当前版本号。"
                  okText="确认回滚"
                  cancelText="取消"
                  onConfirm={() => {
                    if (!filters.projectId || versionActionsUnavailable) {
                      if (versionActionsUnavailable) {
                        message.warning('平台服务暂不可用，当前不能回滚项目版本')
                      }
                      return
                    }
                    void rollbackMutation.mutateAsync({ projectId: filters.projectId, versionId: record.id })
                  }}
                >
                  <Button size="small" danger disabled={versionDataUnavailable || record.is_current}>
                    回滚
                  </Button>
                </Popconfirm>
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
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateRecoveryAt(undefined) }}
        submitter={{ submitButtonProps: { disabled: versionActionsUnavailable } }}
        onFinish={async (values) => {
          if (versionActionsUnavailable || !filters.projectId) {
            message.warning(platformUnavailable ? '平台服务暂不可用，当前不能创建项目版本' : '请先选择应用项目')
            return false
          }
          await createMutation.mutateAsync({
            projectId: filters.projectId,
            payload: values,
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
