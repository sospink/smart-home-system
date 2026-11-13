import { DeleteOutlined, EditOutlined, ExportOutlined, HistoryOutlined, ImportOutlined, MoreOutlined, PlusOutlined } from '@ant-design/icons'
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
import { Alert, App, Button, Dropdown, Popconfirm, Space, Tag, Typography } from 'antd'
import { useState, useSyncExternalStore } from 'react'
import { useNavigate } from 'react-router-dom'

import { StandardFilterCard } from '../../components/common/standard-filter-card'
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { createProject, deleteProject, exportProject, importProjects, listProjects, updateProject } from '../../services/projects'
import { useActiveProjectStore } from '../../stores/active-project-store'
import { useAuthStore } from '../../stores/auth-store'
import type { AppProjectItem, AppProjectPayload, AppProjectLowCodePage, ImportProjectsPayload } from '../../types/api'

interface ProjectFilters {
  keyword: string
  status: string
  targetType: string
}

interface ImportFormValues {
  payload: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: ProjectFilters = {
  keyword: '',
  status: '',
  targetType: '',
}

function renderProjectStatus(status: AppProjectItem['status']) {
  const statusMeta = {
    draft: { color: 'processing', label: '草稿' },
    published: { color: 'success', label: '已发布' },
    archived: { color: 'default', label: '已归档' },
  } as const
  const meta = statusMeta[status]

  return <Tag color={meta.color}>{meta.label}</Tag>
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

function normalizeProjectCode(value: string) {
  return value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
}

function parseImportPayload(payload: string): ImportProjectsPayload['projects'] {
  const parsed = JSON.parse(payload) as
    | AppProjectPayload[]
    | { projects: AppProjectPayload[] }
    | { project: AppProjectPayload; low_code_page?: AppProjectLowCodePage }
  if (Array.isArray(parsed)) {
    return parsed
  }
  if (parsed && 'projects' in parsed && Array.isArray(parsed.projects)) {
    return parsed.projects
  }
  if (parsed && 'project' in parsed && parsed.project) {
    return [{ ...parsed.project, low_code_page: parsed.low_code_page }]
  }
  throw new Error('导入 JSON 格式不正确')
}

export function AppProjectsPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId)
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId)
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )

  const [filters, setFilters] = useState<ProjectFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const [createRecoveryAt, setCreateRecoveryAt] = useState<number | null | undefined>()
  const [importRecoveryAt, setImportRecoveryAt] = useState<number | null | undefined>()
  const [editingProject, setEditingProject] = useState<AppProjectItem | null>(null)
  const [editingRecoveryAt, setEditingRecoveryAt] = useState<number | null | undefined>()
  const createVisible = platformReachable && createRecoveryAt !== undefined && createRecoveryAt === connectivity.lastRecoveredAt
  const importVisible = platformReachable && importRecoveryAt !== undefined && importRecoveryAt === connectivity.lastRecoveredAt
  const editVisible = platformReachable && editingProject !== null && editingRecoveryAt === connectivity.lastRecoveredAt

  const projectsQuery = useQuery({
    queryKey: ['app-projects', filters, pagination],
    queryFn: () =>
      listProjects({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        status: filters.status,
        category: filters.targetType,
      }),
    enabled: platformReachable,
  })

  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt)
  const projectDataUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh
  const projectItems = projectDataUnavailable ? [] : projectsQuery.data?.items ?? []
  const draftCount = projectItems.filter((item) => item.status === 'draft').length
  const publishedCount = projectItems.filter((item) => item.status === 'published').length
  const projectStatsUnavailable = projectDataUnavailable || !projectsQuery.data
  const projectActionsUnavailable = projectDataUnavailable || !projectsQuery.data
  const maxProjectCapacity = 20

  const invalidateProjectQueries = () => {
    void queryClient.invalidateQueries({ queryKey: ['app-projects'] })
    void queryClient.invalidateQueries({ queryKey: ['project-options'] })
  }

  const createMutation = useMutation({
    mutationFn: (payload: AppProjectPayload) => createProject(payload),
    onSuccess: () => {
      message.success('创建应用项目成功')
      setCreateRecoveryAt(undefined)
      invalidateProjectQueries()
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建应用项目失败'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ projectId, payload }: { projectId: number; payload: AppProjectPayload }) =>
      updateProject(projectId, payload),
    onSuccess: () => {
      message.success('保存应用项目成功')
      setEditingProject(null)
      invalidateProjectQueries()
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存应用项目失败'))
    },
  })

  const importMutation = useMutation({
    mutationFn: (projects: AppProjectPayload[]) => importProjects({ projects }),
    onSuccess: (result) => {
      message.success(`导入应用项目成功，共导入 ${result.imported} 个项目`)
      setImportRecoveryAt(undefined)
      invalidateProjectQueries()
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '导入应用项目失败'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (projectId: number) => deleteProject(projectId),
    onSuccess: (_, projectId) => {
      message.success('删除应用项目成功')
      if (activeProjectId === projectId) {
        setActiveProjectId(null)
      }
      invalidateProjectQueries()
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '删除应用项目失败'))
    },
  })

  const handleExport = async (project: AppProjectItem) => {
    if (projectActionsUnavailable) {
      message.warning('平台服务暂不可用，当前不能导出应用项目')
      return
    }

    try {
      const response = await exportProject(project.id)
      const contentDisposition = response.headers['content-disposition'] as string | undefined
      const matchedFileName = contentDisposition?.match(/filename="(.+)"/)?.[1]
      const fileName = matchedFileName || `${project.project_code}.json`
      const blobUrl = window.URL.createObjectURL(response.data)
      const link = document.createElement('a')
      link.href = blobUrl
      link.download = fileName
      link.click()
      window.URL.revokeObjectURL(blobUrl)
      message.success('导出应用项目成功')
    } catch (error) {
      message.error(getRequestErrorDescription(error, '导出应用项目失败'))
    }
  }

  const handleContinueBuild = (project: AppProjectItem) => {
    if (projectActionsUnavailable) {
      message.warning('平台服务暂不可用，当前不能继续开发')
      return
    }

    navigate(`/ide/editor?projectId=${project.id}`)
    message.success(`已切换到项目“${project.name}”继续开发`)
  }

  const commonFormItems = (
    <>
      <ProFormText name="name" label="项目名称" rules={[{ required: true, message: '请输入项目名称' }]} />
      <ProFormText name="project_code" label="项目编码" rules={[{ required: true, message: '请输入项目编码' }]} />
      <ProFormSelect
        name="target_type"
        label="目标端"
        initialValue="Web"
        options={[
          { label: 'Web', value: 'Web' },
          { label: 'H5', value: 'H5' },
        ]}
      />
      <ProFormText name="template_name" label="模板名称" />
      <ProFormText name="owner_name" label="负责人" initialValue={currentUser?.display_name ?? ''} />
      <ProFormText name="entry_path" label="入口路径" />
      <ProFormTextArea name="description" label="项目说明" />
    </>
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '项目总数', value: projectsQuery.data?.total ?? 0, suffix: projectStatsUnavailable ? undefined : '个', formatter: projectStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页草稿', value: draftCount, suffix: projectStatsUnavailable ? undefined : '个', formatter: projectStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '当前页已发布', value: publishedCount, suffix: projectStatsUnavailable ? undefined : '个', formatter: projectStatsUnavailable ? () => '-' : undefined }} />
        <StatisticCard statistic={{ title: '支持容量', value: `${maxProjectCapacity}+`, description: '单用户可持续创建多个应用项目' }} />
      </div>

      <ProCard title="应用项目管理">
        <Typography.Text type="secondary">
          支持创建、保存、导入、导出、删除和继续开发，项目数据按当前工作空间隔离，并衔接版本、打包与发布链路。
        </Typography.Text>
      </ProCard>

      <StandardFilterCard
        title="应用筛选"
        initialValues={initialFilters}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? '',
              status: values.status ?? '',
              targetType: values.targetType ?? '',
            })
            setPagination((current) => ({ ...current, current: 1 }))
            return true
        }}
      >
          <ProFormText name="keyword" label="关键字" placeholder="项目名称 / 编码 / 模板" />
          <ProFormSelect
            name="status"
            label="项目状态"
            options={[
              { label: '草稿', value: 'draft' },
              { label: '已发布', value: 'published' },
              { label: '已归档', value: 'archived' },
            ]}
          />
          <ProFormSelect
            name="targetType"
            label="目标端"
            options={[
              { label: 'Web', value: 'Web' },
              { label: 'H5', value: 'H5' },
            ]}
          />
      </StandardFilterCard>

      {platformReachable && projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目加载失败"
          description={getRequestErrorDescription(projectsQuery.error, '当前无法读取应用项目，请稍后重试。')}
          action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProTable<AppProjectItem>
        rowKey="id"
        search={false}
        options={false}
        locale={{ emptyText: projectDataUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '暂无应用项目' }}
        loading={platformReachable && (projectsQuery.isLoading || projectsQuery.isFetching)}
        headerTitle="应用项目列表"
        dataSource={projectItems}
        toolBarRender={() => [
          <Button key="create" type="primary" icon={<PlusOutlined />} disabled={projectActionsUnavailable} onClick={() => setCreateRecoveryAt(connectivity.lastRecoveredAt)}>
            新建项目
          </Button>,
          <Button key="import" icon={<ImportOutlined />} disabled={projectActionsUnavailable} onClick={() => setImportRecoveryAt(connectivity.lastRecoveredAt)}>
            导入项目
          </Button>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: projectDataUnavailable ? 0 : projectsQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
        columns={[
          { title: '项目名称', dataIndex: 'name', width: 180 },
          { title: '项目编码', dataIndex: 'project_code', width: 180 },
          { title: '目标端', dataIndex: 'target_type', width: 100, render: (_, record) => <Tag>{record.target_type}</Tag> },
          { title: '模板名称', dataIndex: 'template_name', width: 150, render: (value) => value || '-' },
          { title: '模块 / 组件', width: 120, render: (_, record) => `${record.module_count} / ${record.component_count}` },
          { title: '负责人', dataIndex: 'owner_name', width: 120 },
          { title: '状态', dataIndex: 'status', width: 120, render: (_, record) => renderProjectStatus(record.status) },
          { title: '当前版本', dataIndex: 'latest_version', width: 120 },
          { title: '入口路径', dataIndex: 'entry_path', width: 200, ellipsis: true, render: (value) => value || '-' },
          { title: '更新时间', dataIndex: 'updated_at', width: 180, render: (_, record) => formatDateTime(record.updated_at) },
          {
            title: '操作',
            key: 'option',
            width: 240,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8}>
                <Button size="small" type="primary" disabled={projectActionsUnavailable} onClick={() => handleContinueBuild(record)}>继续开发</Button>
                <Button size="small" icon={<HistoryOutlined />} disabled={projectActionsUnavailable} onClick={() => navigate(`/admin/apps/versions?projectId=${record.id}`)}>版本</Button>
                <Dropdown
                  disabled={projectActionsUnavailable}
                  menu={{
                    items: [
                      { key: 'edit', icon: <EditOutlined />, label: '编辑项目' },
                      { key: 'export', icon: <ExportOutlined />, label: '导出项目' },
                    ],
                    onClick: ({ key }) => {
                      if (key === 'edit') {
                        setEditingProject(record)
                        setEditingRecoveryAt(connectivity.lastRecoveredAt)
                        return
                      }
                      if (key === 'export') {
                        void handleExport(record)
                        return
                      }
                    },
                  }}
                  popupRender={(menu) => (
                    <div>
                      {menu}
                      <div style={{ padding: 8 }}>
                        <Popconfirm
                          title="确认删除应用项目？"
                          description="删除后将同步移除项目下的版本、打包、发布和低代码页面记录。"
                          okText="确认删除"
                          cancelText="取消"
                          onConfirm={() => {
                            if (projectActionsUnavailable) {
                              message.warning('平台服务暂不可用，当前不能删除应用项目')
                              return
                            }
                            void deleteMutation.mutateAsync(record.id)
                          }}
                        >
                          <Button danger block size="small" icon={<DeleteOutlined />}>删除项目</Button>
                        </Popconfirm>
                      </div>
                    </div>
                  )}
                >
                  <Button size="small" icon={<MoreOutlined />}>更多</Button>
                </Dropdown>
              </Space>
            ),
          },
        ]}
      />

      <ModalForm<AppProjectPayload>
        title="新建应用项目"
        open={createVisible}
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateRecoveryAt(undefined) }}
        submitter={{ submitButtonProps: { disabled: projectActionsUnavailable } }}
        onFinish={async (values) => {
          if (projectActionsUnavailable) {
            message.warning('平台服务暂不可用，当前不能新建应用项目')
            return false
          }
          const payload: AppProjectPayload = {
            ...values,
            project_code: values.project_code || normalizeProjectCode(values.name ?? ''),
          }
          await createMutation.mutateAsync(payload)
          return true
        }}
      >
        {commonFormItems}
      </ModalForm>

      <ModalForm<AppProjectPayload>
        title="编辑应用项目"
        open={editVisible}
        initialValues={editingProject ?? undefined}
        modalProps={{ destroyOnHidden: true, onCancel: () => setEditingProject(null) }}
        submitter={{ submitButtonProps: { disabled: projectActionsUnavailable } }}
        onFinish={async (values) => {
          if (!editingProject || projectActionsUnavailable) {
            if (projectActionsUnavailable) {
              message.warning('平台服务暂不可用，当前不能保存应用项目')
            }
            return false
          }
          await updateMutation.mutateAsync({
            projectId: editingProject.id,
            payload: values,
          })
          return true
        }}
      >
        {commonFormItems}
      </ModalForm>

      <ModalForm<ImportFormValues>
        title="导入应用项目"
        open={importVisible}
        modalProps={{ destroyOnHidden: true, onCancel: () => setImportRecoveryAt(undefined) }}
        submitter={{ submitButtonProps: { disabled: projectActionsUnavailable } }}
        onFinish={async (values) => {
          if (projectActionsUnavailable) {
            message.warning('平台服务暂不可用，当前不能导入应用项目')
            return false
          }
          try {
            const projects = parseImportPayload(values.payload)
            await importMutation.mutateAsync(projects)
            return true
          } catch (error) {
            message.error(error instanceof Error ? error.message : '导入 JSON 解析失败')
            return false
          }
        }}
      >
        <ProFormTextArea
          name="payload"
          label="导入 JSON"
          rules={[{ required: true }]}
          fieldProps={{ rows: 10 }}
          extra='支持两种格式：`[{...}]` 或 `{ "projects": [{...}] }`。导入内容中的状态、版本、域名和组件统计由系统重新计算。'
        />
      </ModalForm>
    </Space>
  )
}
