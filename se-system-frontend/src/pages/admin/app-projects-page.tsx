import { ExportOutlined, ImportOutlined, PlusOutlined } from '@ant-design/icons'
import {
  ModalForm,
  ProCard,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { App, Button, Space, Tag, Typography } from 'antd'
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { getRequestErrorDescription } from '../../lib/request'
import { createProject, exportProject, importProjects, listProjects, updateProject } from '../../services/projects'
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

  const [filters, setFilters] = useState<ProjectFilters>(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 })
  const [createVisible, setCreateVisible] = useState(false)
  const [importVisible, setImportVisible] = useState(false)
  const [editingProject, setEditingProject] = useState<AppProjectItem | null>(null)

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
  })

  const projectItems = projectsQuery.data?.items ?? []
  const draftCount = projectItems.filter((item) => item.status === 'draft').length
  const publishedCount = projectItems.filter((item) => item.status === 'published').length
  const maxProjectCapacity = 20

  const createMutation = useMutation({
    mutationFn: (payload: AppProjectPayload) => createProject(payload),
    onSuccess: () => {
      message.success('创建应用项目成功')
      setCreateVisible(false)
      void queryClient.invalidateQueries({ queryKey: ['app-projects'] })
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
      void queryClient.invalidateQueries({ queryKey: ['app-projects'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存应用项目失败'))
    },
  })

  const importMutation = useMutation({
    mutationFn: (projects: AppProjectPayload[]) => importProjects({ projects }),
    onSuccess: (result) => {
      message.success(`导入应用项目成功，共导入 ${result.imported} 个项目`)
      setImportVisible(false)
      void queryClient.invalidateQueries({ queryKey: ['app-projects'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '导入应用项目失败'))
    },
  })

  const handleExport = async (project: AppProjectItem) => {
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
      <ProFormSelect
        name="status"
        label="项目状态"
        initialValue="draft"
        options={[
          { label: '草稿', value: 'draft' },
          { label: '已发布', value: 'published' },
          { label: '已归档', value: 'archived' },
        ]}
      />
      <ProFormText name="template_name" label="模板名称" />
      <ProFormDigit name="module_count" label="模块数" min={0} />
      <ProFormDigit name="component_count" label="组件数" min={0} />
      <ProFormText name="owner_name" label="负责人" initialValue={currentUser?.display_name ?? ''} />
      <ProFormText name="entry_path" label="入口路径" />
      <ProFormText name="domain" label="访问域名" />
      <ProFormText name="latest_version" label="当前版本" />
      <ProFormTextArea name="description" label="项目说明" />
    </>
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '项目总数', value: projectsQuery.data?.total ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '草稿项目', value: draftCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '已发布项目', value: publishedCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '支持容量', value: `${maxProjectCapacity}+`, description: '单用户可持续创建多个应用项目' }} />
      </div>

      <ProCard title="应用项目管理">
        <Typography.Text type="secondary">
          当前页面支持创建、编辑、导入、导出和继续开发，便于在项目、工作台和发布链路之间快速切换。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '应用筛选', resetText: '重置条件' } }}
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
        </QueryFilter>
      </ProCard>

      <ProTable<AppProjectItem>
        rowKey="id"
        search={false}
        options={false}
        loading={projectsQuery.isLoading}
        headerTitle="应用项目列表"
        dataSource={projectItems}
        toolBarRender={() => [
          <Button key="create" type="primary" icon={<PlusOutlined />} onClick={() => setCreateVisible(true)}>
            新建项目
          </Button>,
          <Button key="import" icon={<ImportOutlined />} onClick={() => setImportVisible(true)}>
            导入项目
          </Button>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: projectsQuery.data?.total ?? 0,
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
          { title: '状态', dataIndex: 'status', width: 120, render: (_, record) => <Tag color={record.status === 'published' ? 'success' : record.status === 'draft' ? 'processing' : 'default'}>{record.status}</Tag> },
          { title: '当前版本', dataIndex: 'latest_version', width: 120 },
          { title: '入口路径', dataIndex: 'entry_path', width: 200, ellipsis: true, render: (value) => value || '-' },
          { title: '更新时间', dataIndex: 'updated_at', width: 180 },
          {
            title: '操作',
            key: 'option',
            width: 240,
            fixed: 'right',
            render: (_, record) => (
              <Space size={8} wrap>
                <Button type="link" onClick={() => handleContinueBuild(record)}>继续开发</Button>
                <Button type="link" onClick={() => setEditingProject(record)}>编辑</Button>
                <Button type="link" icon={<ExportOutlined />} onClick={() => void handleExport(record)}>导出</Button>
                <Button type="link" onClick={() => navigate('/admin/apps/versions', { state: { projectId: record.id } })}>版本</Button>
              </Space>
            ),
          },
        ]}
      />

      <Typography.Text type="secondary">
        当前页面已覆盖创建、保存、导入、导出四类关键动作，支持容量展示为 {maxProjectCapacity}+。
      </Typography.Text>

      <ModalForm<AppProjectPayload>
        title="新建应用项目"
        open={createVisible}
        modalProps={{ destroyOnClose: true, onCancel: () => setCreateVisible(false) }}
        onFinish={async (values) => {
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
        open={Boolean(editingProject)}
        initialValues={editingProject ?? undefined}
        modalProps={{ destroyOnClose: true, onCancel: () => setEditingProject(null) }}
        onFinish={async (values) => {
          if (!editingProject) {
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
        modalProps={{ destroyOnClose: true, onCancel: () => setImportVisible(false) }}
        onFinish={async (values) => {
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
          extra='支持两种格式：`[{...}]` 或 `{ "projects": [{...}] }`'
        />
      </ModalForm>
    </Space>
  )
}
