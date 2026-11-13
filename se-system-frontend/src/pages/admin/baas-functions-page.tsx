import {
  CodeOutlined,
  DeleteOutlined,
  EditOutlined,
  PlayCircleOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons'
import {
  DrawerForm,
  ProCard,
  ProForm,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from '@ant-design/pro-components'
import Editor from '@monaco-editor/react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Descriptions, Drawer, Empty, Form, Input, Space, Tag, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'

import { HorizontalText } from '../../components/common/horizontal-text'
import { StandardFilterCard } from '../../components/common/standard-filter-card'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { hasPermission } from '../../lib/permissions'
import { getRequestErrorDescription } from '../../lib/request'
import {
  createBaaSFunction,
  deleteBaaSFunction,
  listBaaSFunctions,
  runBaaSFunction,
  updateBaaSFunction,
} from '../../services/baas'
import { useAuthStore } from '../../stores/auth-store'
import type { BaaSFunctionItem, BaaSFunctionPayload, BaaSFunctionRunResult } from '../../types/api'

interface Filters {
  keyword: string
  runtime: string
  status: string
  triggerType: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialFilters: Filters = {
  keyword: '',
  runtime: '',
  status: '',
  triggerType: '',
}

const defaultNodeSource = `exports.handler = async (payload, context) => {
  const devices = Array.isArray(payload.devices) ? payload.devices : [];
  const onlineCount = devices.filter((item) => item.status === 'online').length;

  return {
    requestId: context.requestId,
    triggerType: context.triggerType,
    total: devices.length,
    onlineCount,
    generatedAt: new Date().toISOString(),
  };
};`

const defaultPythonSource = `def handler(payload, context=None):
    devices = payload.get("devices", [])
    online_count = len([item for item in devices if item.get("status") == "online"])
    context = context or {}
    return {
        "requestId": context.get("requestId"),
        "triggerType": context.get("triggerType"),
        "total": len(devices),
        "onlineCount": online_count,
        "generatedAt": payload.get("timestamp", "2026-04-13T10:00:00+08:00"),
    }`

const executionPayloadTemplates: Record<BaaSFunctionItem['trigger_type'], string> = {
  http: `{
  "request": {
    "method": "POST",
    "path": "/api/functions/device-summary",
    "headers": {
      "x-request-id": "req-http-20260413-001"
    }
  },
  "devices": [
    { "deviceCode": "dev-001", "status": "online" },
    { "deviceCode": "dev-002", "status": "offline" },
    { "deviceCode": "dev-003", "status": "online" }
  ],
  "timestamp": "2026-04-13T10:00:00+08:00"
}`,
  schedule: `{
  "schedule": {
    "taskCode": "nightly-device-check",
    "cron": "0 */10 * * * *",
    "triggeredAt": "2026-04-13T10:00:00+08:00"
  },
  "devices": [
    { "deviceCode": "dev-001", "status": "online" },
    { "deviceCode": "dev-002", "status": "offline" }
  ],
  "timestamp": "2026-04-13T10:00:00+08:00"
}`,
  'device-event': `{
  "event": {
    "eventType": "device.status.changed",
    "deviceCode": "dev-001",
    "previousStatus": "offline",
    "currentStatus": "online"
  },
  "devices": [
    { "deviceCode": "dev-001", "status": "online" },
    { "deviceCode": "dev-002", "status": "offline" }
  ],
  "timestamp": "2026-04-13T10:00:00+08:00"
}`,
}

function formatDateTime(value?: string) {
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
    second: '2-digit',
  }).format(new Date(value))
}

function formatDuration(value?: number) {
  if (!value) {
    return '-'
  }

  return `${value} ms`
}

function renderRuntime(runtime: BaaSFunctionItem['runtime']) {
  return runtime === 'python' ? <Tag color="green">Python</Tag> : <Tag color="blue">Node.js</Tag>
}

function renderStatus(status: BaaSFunctionItem['status']) {
  return status === 'disabled' ? <Tag color="default">停用</Tag> : <Tag color="success">启用</Tag>
}

function renderTriggerType(triggerType: BaaSFunctionItem['trigger_type']) {
  switch (triggerType) {
    case 'schedule':
      return <Tag color="gold">定时触发</Tag>
    case 'device-event':
      return <Tag color="purple">设备事件</Tag>
    default:
      return <Tag color="processing">HTTP触发</Tag>
  }
}

function renderRunStatus(status: BaaSFunctionItem['last_run_status']) {
  switch (status) {
    case 'success':
      return <Tag color="success">执行成功</Tag>
    case 'failed':
      return <Tag color="error">执行失败</Tag>
    default:
      return <Tag>待执行</Tag>
  }
}

function buildDefaultSource(runtime: BaaSFunctionItem['runtime']) {
  return runtime === 'python' ? defaultPythonSource : defaultNodeSource
}

function getExecutionTemplate(triggerType: BaaSFunctionItem['trigger_type']) {
  return executionPayloadTemplates[triggerType] ?? executionPayloadTemplates.http
}

function prettifyJson(value: string) {
  try {
    return JSON.stringify(JSON.parse(value), null, 2)
  } catch {
    return value
  }
}

function getOutputPreview(value?: string) {
  if (!value) {
    return '-'
  }

  return prettifyJson(value)
}

export function BaaSFunctionsPage() {
  const { message, modal } = App.useApp()
  const [form] = Form.useForm<BaaSFunctionPayload>()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)
  const canManageFunctions = hasPermission(currentUser, 'baas.manage')
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const [filters, setFilters] = useState(initialFilters)
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 8 })
  const [drawerVisible, setDrawerVisible] = useState(false)
  const [editingFunction, setEditingFunction] = useState<BaaSFunctionItem | null>(null)
  const [editorRuntime, setEditorRuntime] = useState<BaaSFunctionItem['runtime']>('nodejs')
  const [editorSource, setEditorSource] = useState(defaultNodeSource)
  const [selectedFunctionId, setSelectedFunctionId] = useState<number>()
  const [sourcePreviewVisible, setSourcePreviewVisible] = useState(false)
  const [runPayload, setRunPayload] = useState(getExecutionTemplate('http'))
  const [lastRunResult, setLastRunResult] = useState<BaaSFunctionRunResult | null>(null)

  const functionsQuery = useQuery({
    queryKey: ['baas-functions', filters, pagination],
    queryFn: () =>
      listBaaSFunctions({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        runtime: filters.runtime,
        status: filters.status,
        triggerType: filters.triggerType,
      }),
    enabled: connectivity.browserOnline && connectivity.backendReachable,
  })

  const createMutation = useMutation({
    mutationFn: (payload: BaaSFunctionPayload) => createBaaSFunction(payload),
    onSuccess: (result) => {
      message.success('创建云函数成功')
      setDrawerVisible(false)
      setEditingFunction(null)
      setSelectedFunctionId(result.id)
      void queryClient.invalidateQueries({ queryKey: ['baas-functions'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建云函数失败'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ functionId, payload }: { functionId: number; payload: BaaSFunctionPayload }) =>
      updateBaaSFunction(functionId, payload),
    onSuccess: (result) => {
      message.success('保存云函数成功')
      setDrawerVisible(false)
      setEditingFunction(null)
      setSelectedFunctionId(result.id)
      void queryClient.invalidateQueries({ queryKey: ['baas-functions'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存云函数失败'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (functionId: number) => deleteBaaSFunction(functionId),
    onSuccess: () => {
      message.success('删除云函数成功')
      setLastRunResult(null)
      setSelectedFunctionId(undefined)
      void queryClient.invalidateQueries({ queryKey: ['baas-functions'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '删除云函数失败'))
    },
  })

  const runMutation = useMutation({
    mutationFn: ({ functionId, payloadJson }: { functionId: number; payloadJson: string }) =>
      runBaaSFunction(functionId, {
        payload_json: payloadJson,
      }),
    onSuccess: (result) => {
      message.success(`执行云函数成功，耗时 ${result.duration_ms} ms`)
      setSelectedFunctionId(result.function.id)
      setLastRunResult(result)
      void queryClient.invalidateQueries({ queryKey: ['baas-functions'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '执行云函数失败'))
    },
  })

  const functionsUnavailable =
    !connectivity.browserOnline ||
    !connectivity.backendReachable ||
    functionsQuery.isError
  const summary = functionsUnavailable ? undefined : functionsQuery.data?.summary
  const functionItems = useMemo(
    () => (functionsUnavailable ? [] : functionsQuery.data?.items ?? []),
    [functionsQuery.data?.items, functionsUnavailable],
  )
  const functionWriteActionsDisabled =
    !canManageFunctions ||
    functionsUnavailable ||
    functionsQuery.isLoading ||
    !functionsQuery.data

  const selectedFunction = useMemo(() => {
    const current = functionItems.find((item) => item.id === selectedFunctionId) ?? functionItems[0]
    if (!current) {
      return undefined
    }

    if (lastRunResult?.function.id === current.id) {
      return lastRunResult.function
    }

    return current
  }, [functionItems, lastRunResult, selectedFunctionId])

  const runtimeOptions = useMemo(
    () => [
      { label: 'Node.js', value: 'nodejs' },
      { label: 'Python', value: 'python' },
    ],
    [],
  )

  const activeRunResult = selectedFunction && lastRunResult?.function.id === selectedFunction.id ? lastRunResult : null
  const runOutput = activeRunResult?.output ?? selectedFunction?.last_run_output ?? ''
  const runLog = activeRunResult?.log ?? selectedFunction?.last_run_log ?? ''
  const runDuration = activeRunResult?.duration_ms ?? selectedFunction?.last_run_duration_ms

  const syncRunTemplate = (triggerType: BaaSFunctionItem['trigger_type']) => {
    setRunPayload(getExecutionTemplate(triggerType))
  }

  const openCreateDrawer = () => {
    const initialSource = buildDefaultSource('nodejs')

    setEditingFunction(null)
    setEditorRuntime('nodejs')
    setEditorSource(initialSource)
    form.setFieldsValue({
      runtime: 'nodejs',
      status: 'active',
      trigger_type: 'http',
      timeout_seconds: 15,
      entry_handler: 'handler',
      source_code: initialSource,
      description: '用于工作空间内部业务编排与轻量事件处理。',
    })
    syncRunTemplate('http')
    setDrawerVisible(true)
  }

  const openEditDrawer = (record: BaaSFunctionItem) => {
    setEditingFunction(record)
    setEditorRuntime(record.runtime)
    setEditorSource(record.source_code)
    form.setFieldsValue({
      name: record.name,
      function_code: record.function_code,
      runtime: record.runtime,
      status: record.status,
      trigger_type: record.trigger_type,
      timeout_seconds: record.timeout_seconds,
      entry_handler: record.entry_handler,
      description: record.description,
      source_code: record.source_code,
    })
    syncRunTemplate(record.trigger_type)
    setDrawerVisible(true)
  }

  const applyRuntimeTemplate = (runtime: BaaSFunctionItem['runtime']) => {
    const nextSource = buildDefaultSource(runtime)
    setEditorRuntime(runtime)
    setEditorSource(nextSource)
    form.setFieldValue('runtime', runtime)
    form.setFieldValue('entry_handler', 'handler')
    form.setFieldValue('source_code', nextSource)
  }

  const handleRun = async (record: BaaSFunctionItem) => {
    let normalizedPayload: string
    try {
      normalizedPayload = JSON.stringify(JSON.parse(runPayload), null, 2)
    } catch {
      message.error('执行上下文必须是合法 JSON，请先修正后再执行')
      return
    }

    setRunPayload(normalizedPayload)
    await runMutation.mutateAsync({ functionId: record.id, payloadJson: normalizedPayload }).catch(() => undefined)
  }

  const showDeleteConfirm = (record: BaaSFunctionItem) => {
    let confirmValue = ''
    let confirmInstance: { update: (config: Record<string, unknown>) => void } | null = null

    confirmInstance = modal.confirm({
      title: '确认删除云函数？',
      okText: '确认删除',
      cancelText: '取消',
      okButtonProps: { danger: true, disabled: true, loading: deleteMutation.isPending },
      content: (
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Typography.Text>
            删除后将无法恢复函数“{record.name}”的源码、最近执行日志以及运行结果。
          </Typography.Text>
          <Alert
            showIcon
            type="warning"
            message="为避免误删，请输入函数编码后再确认"
            description={`请输入：${record.function_code}`}
          />
          <Input
            placeholder="请输入函数编码完成确认"
            onChange={(event) => {
              confirmValue = event.target.value.trim()
              confirmInstance?.update({
                okButtonProps: {
                  danger: true,
                  disabled: confirmValue !== record.function_code,
                  loading: deleteMutation.isPending,
                },
              })
            }}
          />
        </Space>
      ),
      onOk: async () => {
        if (confirmValue !== record.function_code) {
          message.error('函数编码校验未通过，已取消删除')
          return Promise.reject(new Error('invalid function code'))
        }

        await deleteMutation.mutateAsync(record.id)
      },
    })
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '函数总数', value: summary?.total_count ?? '-', suffix: '个' }} />
        <StatisticCard statistic={{ title: '启用函数', value: summary?.active_count ?? '-', suffix: '个' }} />
        <StatisticCard statistic={{ title: 'Node.js', value: summary?.node_function_count ?? '-', suffix: '个' }} />
        <StatisticCard
          statistic={{
            title: '最大超时上限',
            value: summary?.max_timeout_seconds ?? '-',
            suffix: summary ? '秒' : undefined,
          }}
        />
      </div>

      <ProCard title="当前工作空间">
        <Space size={8} wrap>
          <Tag>{currentUser?.workspace_name ?? '未选择工作空间'}</Tag>
          {currentUser?.tenant_code ? <Tag color="blue">租户：{currentUser.tenant_code}</Tag> : null}
          {!canManageFunctions ? <Tag color="warning">当前账号仅可查看，不可管理云函数</Tag> : null}
          <Tag color="green">执行超时上限 60 秒</Tag>
          <Tag color="purple">源码危险能力已拦截</Tag>
        </Space>
      </ProCard>

      {functionsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="云函数列表加载失败"
          description={getRequestErrorDescription(functionsQuery.error, '当前无法获取云函数列表，请稍后重试。')}
          action={<Button onClick={() => void functionsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <div className="baas-functions-layout">
        <div className="baas-functions-layout__main">
          <StandardFilterCard
            title="函数筛选"
            onReset={async () => {
              setFilters(initialFilters)
              setPagination((current) => ({ ...current, current: 1 }))
              return true
            }}
            onFinish={async (values) => {
              setFilters({
                keyword: values.keyword ?? '',
                runtime: values.runtime ?? '',
                status: values.status ?? '',
                triggerType: values.triggerType ?? '',
              })
              setPagination((current) => ({ ...current, current: 1 }))
            }}
          >
            <ProFormText name="keyword" label="关键字" placeholder="函数名称 / 编码 / 描述 / 创建人" />
            <ProFormSelect name="runtime" label="运行时" fieldProps={{ allowClear: true }} options={runtimeOptions} />
            <ProFormSelect
              name="status"
              label="函数状态"
              fieldProps={{ allowClear: true }}
              valueEnum={{ active: '启用', disabled: '停用' }}
            />
            <ProFormSelect
              name="triggerType"
              label="触发方式"
              fieldProps={{ allowClear: true }}
              valueEnum={{
                http: 'HTTP触发',
                schedule: '定时触发',
                'device-event': '设备事件',
              }}
            />
          </StandardFilterCard>

          <ProCard
            title="云函数列表"
            extra={
              <Button type="primary" icon={<PlusOutlined />} disabled={functionWriteActionsDisabled} onClick={openCreateDrawer}>
                新建云函数
              </Button>
            }
          >
            <ProTable<BaaSFunctionItem>
              rowKey="id"
              search={false}
              options={false}
              dataSource={functionItems}
              loading={functionsQuery.isLoading}
              locale={{
                emptyText: functionsUnavailable
                    ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
                    : functionsQuery.isLoading
                      ? '云函数加载中'
                    : <Empty description="当前工作空间下暂无云函数" />,
              }}
              pagination={{
                current: pagination.current,
                pageSize: pagination.pageSize,
                total: functionsUnavailable ? 0 : functionsQuery.data?.total ?? 0,
                position: ['bottomRight'],
                onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
              }}
              scroll={{ x: 'max-content' }}
              columns={[
                {
                  title: '函数编码',
                  dataIndex: 'function_code',
                  width: 220,
                  fixed: 'left',
                  render: (_, record) => (
                    <Button type="link" style={{ paddingInline: 0 }} onClick={() => setSelectedFunctionId(record.id)}>
                      <HorizontalText value={record.function_code} maxWidth={200} strong />
                    </Button>
                  ),
                },
                {
                  title: '函数名称',
                  dataIndex: 'name',
                  width: 180,
                  render: (_, record) => <HorizontalText value={record.name} maxWidth={160} />,
                },
                {
                  title: '函数说明',
                  dataIndex: 'description',
                  width: 240,
                  render: (_, record) => <HorizontalText value={record.description || '-'} maxWidth={220} />,
                },
                {
                  title: '运行时',
                  dataIndex: 'runtime',
                  width: 100,
                  render: (_, record) => renderRuntime(record.runtime),
                },
                {
                  title: '触发方式',
                  dataIndex: 'trigger_type',
                  width: 120,
                  render: (_, record) => renderTriggerType(record.trigger_type),
                },
                {
                  title: '入口函数',
                  dataIndex: 'entry_handler',
                  width: 120,
                  render: (_, record) => <HorizontalText value={record.entry_handler} maxWidth={100} />,
                },
                {
                  title: '超时时间',
                  dataIndex: 'timeout_seconds',
                  width: 110,
                  render: (_, record) => <HorizontalText value={`${record.timeout_seconds} 秒`} maxWidth={90} />,
                },
                {
                  title: '状态',
                  dataIndex: 'status',
                  width: 90,
                  render: (_, record) => renderStatus(record.status),
                },
                {
                  title: '最近执行',
                  dataIndex: 'last_run_status',
                  width: 110,
                  render: (_, record) => renderRunStatus(record.last_run_status),
                },
                {
                  title: '最近耗时',
                  dataIndex: 'last_run_duration_ms',
                  width: 100,
                  render: (_, record) => <HorizontalText value={formatDuration(record.last_run_duration_ms)} maxWidth={80} />,
                },
                {
                  title: '最近执行时间',
                  dataIndex: 'last_run_at',
                  width: 170,
                  render: (_, record) => <HorizontalText value={formatDateTime(record.last_run_at)} maxWidth={150} />,
                },
                {
                  title: '创建人',
                  dataIndex: 'created_by',
                  width: 120,
                  render: (_, record) => <HorizontalText value={record.created_by || '-'} maxWidth={100} />,
                },
                {
                  title: '更新时间',
                  dataIndex: 'updated_at',
                  width: 170,
                  render: (_, record) => <HorizontalText value={formatDateTime(record.updated_at)} maxWidth={150} />,
                },
                {
                  title: '操作',
                  dataIndex: 'option',
                  fixed: 'right',
                  width: 280,
                  render: (_, record) => (
                    <Space size={4} wrap>
                      <Button type="link" onClick={() => setSelectedFunctionId(record.id)}>
                        查看结果
                      </Button>
                      <Button type="link" icon={<CodeOutlined />} onClick={() => {
                        setSelectedFunctionId(record.id)
                        setSourcePreviewVisible(true)
                      }}>
                        源码预览
                      </Button>
                      <Button type="link" icon={<EditOutlined />} disabled={functionWriteActionsDisabled} onClick={() => openEditDrawer(record)}>
                        编辑
                      </Button>
                      <Button
                        type="link"
                        icon={<PlayCircleOutlined />}
                        loading={runMutation.isPending && selectedFunctionId === record.id}
                        disabled={functionWriteActionsDisabled}
                        onClick={() => void handleRun(record)}
                      >
                        立即执行
                      </Button>
                      <Button
                        type="link"
                        icon={<DeleteOutlined />}
                        danger
                        disabled={functionWriteActionsDisabled}
                        onClick={() => showDeleteConfirm(record)}
                      >
                        删除
                      </Button>
                    </Space>
                  ),
                },
              ]}
            />
          </ProCard>
        </div>

        <ProCard
          title="函数执行与结果回显"
          className="baas-functions-layout__side"
          extra={
            selectedFunction ? (
              <Space size={8}>
                <Button icon={<CodeOutlined />} onClick={() => setSourcePreviewVisible(true)}>
                  源码预览
                </Button>
                <Button disabled={functionWriteActionsDisabled} icon={<EditOutlined />} onClick={() => openEditDrawer(selectedFunction)}>
                  编辑源码
                </Button>
              </Space>
            ) : null
          }
        >
          {!selectedFunction ? (
            <Empty description="当前没有可查看的云函数，请先创建一条函数定义。" />
          ) : (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <Descriptions
                bordered
                size="small"
                column={1}
                items={[
                  { key: 'code', label: '函数编码', children: <HorizontalText value={selectedFunction.function_code} /> },
                  { key: 'name', label: '函数名称', children: <HorizontalText value={selectedFunction.name} /> },
                  { key: 'runtime', label: '运行时', children: renderRuntime(selectedFunction.runtime) },
                  { key: 'trigger', label: '触发方式', children: renderTriggerType(selectedFunction.trigger_type) },
                  { key: 'handler', label: '入口函数', children: <HorizontalText value={selectedFunction.entry_handler} /> },
                  { key: 'timeout', label: '执行上限', children: <HorizontalText value={`${selectedFunction.timeout_seconds} 秒`} /> },
                  { key: 'status', label: '函数状态', children: renderStatus(selectedFunction.status) },
                  { key: 'runStatus', label: '最近结果', children: renderRunStatus(selectedFunction.last_run_status) },
                  { key: 'runDuration', label: '最近耗时', children: <HorizontalText value={formatDuration(runDuration)} /> },
                  { key: 'updatedAt', label: '更新时间', children: <HorizontalText value={formatDateTime(selectedFunction.updated_at)} /> },
                  { key: 'createdBy', label: '创建人', children: <HorizontalText value={selectedFunction.created_by || '-'} /> },
                  { key: 'desc', label: '函数说明', children: <HorizontalText value={selectedFunction.description || '-'} /> },
                ]}
              />

              <ProCard title="执行上下文 JSON" size="small">
                <Space direction="vertical" size={12} style={{ width: '100%' }}>
                  <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                    可填写 HTTP 请求体、定时任务上下文或设备事件上下文。点击模板快捷填充后，可继续补充业务字段。
                  </Typography.Paragraph>
                  <div className="baas-function-run-actions">
                    <Space size={8} wrap>
                      <Button size="small" onClick={() => syncRunTemplate(selectedFunction.trigger_type)}>
                        套用当前触发模板
                      </Button>
                      <Button size="small" onClick={() => setRunPayload(getExecutionTemplate('http'))}>
                        HTTP模板
                      </Button>
                      <Button size="small" onClick={() => setRunPayload(getExecutionTemplate('schedule'))}>
                        定时模板
                      </Button>
                      <Button size="small" onClick={() => setRunPayload(getExecutionTemplate('device-event'))}>
                        事件模板
                      </Button>
                    </Space>
                    <Space size={8} wrap>
                      <Button size="small" icon={<ReloadOutlined />} onClick={() => setRunPayload(prettifyJson(runPayload))}>
                        格式化 JSON
                      </Button>
                      <Button
                        type="primary"
                        icon={<PlayCircleOutlined />}
                        loading={runMutation.isPending}
                        disabled={functionWriteActionsDisabled}
                        onClick={() => void handleRun(selectedFunction)}
                      >
                        立即执行
                      </Button>
                    </Space>
                  </div>
                  <Input.TextArea value={runPayload} rows={12} onChange={(event) => setRunPayload(event.target.value)} />
                </Space>
              </ProCard>

              <ProCard title="最近执行结果" size="small">
                <Space direction="vertical" size={12} style={{ width: '100%' }}>
                  {activeRunResult ? (
                    <Alert
                      showIcon
                      type="success"
                      message="已展示本次调试执行结果"
                      description={`最近一次手动执行耗时 ${activeRunResult.duration_ms} ms，列表数据刷新后会同步到历史信息。`}
                    />
                  ) : null}
                  <Descriptions
                    bordered
                    size="small"
                    column={1}
                    items={[
                      { key: 'runAt', label: '执行时间', children: formatDateTime(selectedFunction.last_run_at) },
                      { key: 'runState', label: '执行状态', children: renderRunStatus(selectedFunction.last_run_status) },
                      { key: 'runMs', label: '执行耗时', children: formatDuration(runDuration) },
                    ]}
                  />
                  <div>
                    <Typography.Text type="secondary">运行输出</Typography.Text>
                    <pre className="baas-code-block">{getOutputPreview(runOutput)}</pre>
                  </div>
                  <div>
                    <Typography.Text type="secondary">执行日志</Typography.Text>
                    <pre className="baas-code-block baas-code-block--dark">{runLog || '-'}</pre>
                  </div>
                </Space>
              </ProCard>
            </Space>
          )}
        </ProCard>
      </div>

      <Drawer
        title={selectedFunction ? `源码预览｜${selectedFunction.name}` : '源码预览'}
        open={sourcePreviewVisible}
        width={880}
        destroyOnHidden
        onClose={() => setSourcePreviewVisible(false)}
        extra={
          selectedFunction ? (
            <Space size={8}>
              <Button onClick={() => setSourcePreviewVisible(false)}>关闭</Button>
              <Button
                type="primary"
                disabled={functionWriteActionsDisabled}
                icon={<EditOutlined />}
                onClick={() => {
                  setSourcePreviewVisible(false)
                  openEditDrawer(selectedFunction)
                }}
              >
                打开源码编辑抽屉
              </Button>
            </Space>
          ) : null
        }
      >
        {!selectedFunction ? (
          <Empty description="暂无可预览源码的函数" />
        ) : (
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <Descriptions
              bordered
              size="small"
              column={2}
              items={[
                { key: 'runtime', label: '运行时', children: renderRuntime(selectedFunction.runtime) },
                { key: 'handler', label: '入口函数', children: selectedFunction.entry_handler },
                { key: 'trigger', label: '触发方式', children: renderTriggerType(selectedFunction.trigger_type) },
                { key: 'timeout', label: '超时时间', children: `${selectedFunction.timeout_seconds} 秒` },
              ]}
            />
            <Editor
              height="72vh"
              language={selectedFunction.runtime === 'python' ? 'python' : 'javascript'}
              theme="vs-dark"
              value={selectedFunction.source_code}
              options={{ readOnly: true, minimap: { enabled: false } }}
            />
          </Space>
        )}
      </Drawer>

      <DrawerForm<BaaSFunctionPayload>
        title={editingFunction ? '编辑云函数' : '新建云函数'}
        open={canManageFunctions && drawerVisible}
        width={960}
        form={form}
        submitter={{
          searchConfig: {
            submitText: editingFunction ? '保存函数' : '创建函数',
            resetText: '关闭',
          },
          resetButtonProps: {
            onClick: () => {
              setDrawerVisible(false)
              setEditingFunction(null)
            },
          },
          submitButtonProps: {
            disabled: functionWriteActionsDisabled,
            loading: createMutation.isPending || updateMutation.isPending,
          },
        }}
        drawerProps={{
          destroyOnHidden: true,
          onClose: () => {
            setDrawerVisible(false)
            setEditingFunction(null)
          },
        }}
        onFinish={async (values) => {
          if (functionWriteActionsDisabled) {
            message.warning('平台服务暂不可达，当前无法保存云函数')
            return false
          }
          const payload: BaaSFunctionPayload = {
            name: values.name,
            function_code: values.function_code,
            runtime: values.runtime,
            status: values.status,
            trigger_type: values.trigger_type,
            timeout_seconds: values.timeout_seconds,
            entry_handler: values.entry_handler,
            description: values.description,
            source_code: values.source_code,
            created_by: currentUser?.display_name ?? currentUser?.username,
          }

          if (editingFunction) {
            await updateMutation.mutateAsync({ functionId: editingFunction.id, payload })
            return true
          }

          await createMutation.mutateAsync(payload)
          return true
        }}
      >
        <Alert
          showIcon
          type="info"
          style={{ marginBottom: 16 }}
          message="源码编辑抽屉"
          description="运行时切换时可自动套用默认模板；若需要恢复模板，可使用下方工具栏重新填充标准示例源码。"
        />
        <ProForm.Group>
          <ProFormText name="name" label="函数名称" width="md" rules={[{ required: true, message: '请输入函数名称' }]} />
          <ProFormText name="function_code" label="函数编码" width="md" />
        </ProForm.Group>
        <ProForm.Group>
          <ProFormSelect
            name="runtime"
            label="运行时"
            width="sm"
            options={runtimeOptions}
            rules={[{ required: true, message: '请选择运行时' }]}
            fieldProps={{
              onChange: (value) => {
                const runtimeValue = value as BaaSFunctionItem['runtime']
                applyRuntimeTemplate(runtimeValue)
              },
            }}
          />
          <ProFormSelect
            name="status"
            label="函数状态"
            width="sm"
            valueEnum={{ active: '启用', disabled: '停用' }}
            rules={[{ required: true, message: '请选择函数状态' }]}
          />
          <ProFormSelect
            name="trigger_type"
            label="触发方式"
            width="sm"
            valueEnum={{
              http: 'HTTP触发',
              schedule: '定时触发',
              'device-event': '设备事件',
            }}
            rules={[{ required: true, message: '请选择触发方式' }]}
            fieldProps={{
              onChange: (value) => {
                syncRunTemplate(value as BaaSFunctionItem['trigger_type'])
              },
            }}
          />
          <ProFormDigit
            name="timeout_seconds"
            label="超时时间（秒）"
            width="sm"
            min={1}
            max={60}
            rules={[{ required: true, message: '请输入超时时间' }]}
          />
        </ProForm.Group>
        <ProForm.Group>
          <ProFormText name="entry_handler" label="入口函数" width="sm" rules={[{ required: true, message: '请输入入口函数' }]} />
          <ProFormTextArea name="description" label="函数说明" width="xl" fieldProps={{ rows: 2, maxLength: 200, showCount: true }} />
        </ProForm.Group>
        <ProForm.Item label="源码模板工具栏" style={{ marginBottom: 12 }}>
          <div className="baas-function-editor__toolbar">
            <Space size={8} wrap>
              <Button size="small" onClick={() => applyRuntimeTemplate('nodejs')}>
                套用 Node.js 默认模板
              </Button>
              <Button size="small" onClick={() => applyRuntimeTemplate('python')}>
                套用 Python 默认模板
              </Button>
            </Space>
            <Typography.Text type="secondary">
              当前语言：{editorRuntime === 'python' ? 'Python' : 'Node.js'}
            </Typography.Text>
          </div>
        </ProForm.Item>
        <ProForm.Item name="source_code" label="函数源码" rules={[{ required: true, message: '请填写函数源码' }]}>
          <Editor
            height="420px"
            language={editorRuntime === 'python' ? 'python' : 'javascript'}
            theme="vs-dark"
            value={editorSource}
            onChange={(value) => {
              const nextValue = value ?? ''
              setEditorSource(nextValue)
              form.setFieldValue('source_code', nextValue)
            }}
            options={{ minimap: { enabled: false } }}
          />
        </ProForm.Item>
      </DrawerForm>
    </Space>
  )
}
