import {
  ClockCircleOutlined,
  CopyOutlined,
  HeartFilled,
  HeartOutlined,
  ReloadOutlined,
  SendOutlined,
  StarOutlined,
} from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, App, Button, Empty, Input, List, Select, Space, Tabs, Tag, Tooltip, Typography } from 'antd'
import type { Dispatch, SetStateAction } from 'react'
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import { useLocation } from 'react-router-dom'

import { CodePreview } from '../../components/common/code-preview'
import { HorizontalText } from '../../components/common/horizontal-text'
import { copyTextToClipboard } from '../../lib/clipboard'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { executeAPIDebugger, getAPIRESTCatalog } from '../../services/api-platform'
import type {
  APIDebuggerExecuteResult,
  APIEndpointItem,
  APIParameterField,
} from '../../types/api'

const DEBUGGER_FAVORITES_KEY = 'api-platform-debugger-favorites'
const DEBUGGER_HISTORY_KEY = 'api-platform-debugger-history'
const DEBUGGER_RECENT_KEY = 'api-platform-debugger-recent'

interface DebuggerHistoryItem {
  entryId: string
  name: string
  statusCode: number
  createdAt: string
}

interface DebuggerRouteState {
  entryId?: string
  pathParams?: Record<string, string | number>
  queryParams?: Record<string, string | number>
  headers?: Record<string, string | number>
  bodyText?: string
}

function safeParseArray(value: string | null) {
  if (!value) {
    return []
  }

  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function safeParseHistory(value: string | null) {
  const parsed = safeParseArray(value)
  return parsed.filter((item): item is DebuggerHistoryItem => {
    return Boolean(item && typeof item === 'object' && 'entryId' in item && 'name' in item)
  })
}

function buildInitialFieldMap(fields: APIParameterField[]) {
  return fields.reduce<Record<string, string>>((accumulator, field) => {
    accumulator[field.name] = field.default_value ?? ''
    return accumulator
  }, {})
}

function buildInitialBodyText(entry?: APIEndpointItem | null) {
  if (!entry || entry.request_schema.body_mode !== 'json') {
    return ''
  }

  const trimmedSample = entry.request_example.trim()
  if (trimmedSample.startsWith('{') || trimmedSample.startsWith('[')) {
    return trimmedSample
  }

  const bodyFields = entry.request_schema.body_fields ?? []
  if (!bodyFields.length) {
    return ''
  }

  const bodyObject = bodyFields.reduce<Record<string, string>>((accumulator, field) => {
    accumulator[field.name] = field.default_value ?? ''
    return accumulator
  }, {})
  return JSON.stringify(bodyObject, null, 2)
}

function formatJson(value: unknown) {
  return JSON.stringify(value, null, 2)
}

function getDebuggerResultError(result: APIDebuggerExecuteResult) {
  if (result.success) {
    return ''
  }

  if (result.response_body && typeof result.response_body === 'object') {
    const body = result.response_body as { message?: unknown; error?: unknown }
    const message = body.message ?? body.error
    if (typeof message === 'string' && message.trim()) {
      return message
    }
  }

  return `接口返回状态码 ${result.status_code}`
}

function compactRecord(record: Record<string, string>) {
  return Object.fromEntries(Object.entries(record).filter(([, value]) => String(value ?? '').trim() !== ''))
}

function normalizeRouteParams(params?: Record<string, string | number>) {
  return Object.fromEntries(
    Object.entries(params ?? {}).map(([key, value]) => [key, String(value ?? '')]),
  )
}

function tryParseBodyText(bodyText: string) {
  const trimmedBody = bodyText.trim()
  if (!trimmedBody) {
    return undefined
  }

  try {
    return JSON.parse(trimmedBody)
  } catch {
    return trimmedBody
  }
}

function getRoutePresetCollectionId(routePreset?: DebuggerRouteState | null) {
  const queryCollectionId = routePreset?.queryParams?.collectionId
  if (queryCollectionId !== undefined && String(queryCollectionId).trim() !== '') {
    return String(queryCollectionId)
  }

  if (!routePreset?.bodyText) {
    return ''
  }

  try {
    const bodyObject = JSON.parse(routePreset.bodyText) as { collection_id?: string | number }
    return bodyObject.collection_id !== undefined ? String(bodyObject.collection_id) : ''
  } catch {
    return ''
  }
}

function getRoutePresetRecordId(routePreset?: DebuggerRouteState | null) {
  const recordId = routePreset?.pathParams?.id
  return recordId !== undefined && String(recordId).trim() !== '' ? String(recordId) : ''
}

function buildBodyTextWithCollectionId(bodyText: string, collectionId: string) {
  if (!collectionId) {
    return bodyText
  }

  try {
    const bodyObject = JSON.parse(bodyText || '{}') as Record<string, unknown>
    bodyObject.collection_id = Number.isNaN(Number(collectionId)) ? collectionId : Number(collectionId)
    return JSON.stringify(bodyObject, null, 2)
  } catch {
    return bodyText
  }
}

function getMethodTagColor(method?: string) {
  switch (method) {
    case 'GET':
      return 'blue'
    case 'POST':
      return 'green'
    case 'PUT':
      return 'orange'
    case 'PATCH':
      return 'purple'
    case 'DELETE':
      return 'red'
    default:
      return 'default'
  }
}

function isWriteOperation(entry?: APIEndpointItem | null) {
  return Boolean(entry && entry.method !== 'GET')
}

function getOperationWarning(entry?: APIEndpointItem | null) {
  if (!entry || !isWriteOperation(entry)) {
    return null
  }

  if (entry.id === 'devices-control') {
    return {
      title: '该请求会立即执行设备控制',
      description: '请核对设备 ID 和控制指令。目标为真实接入设备时，操作会直接作用于现场硬件。',
    }
  }
  if (entry.id === 'scenes-execute') {
    return {
      title: '该请求会立即执行智慧家居场景',
      description: '请先核对场景 ID 及其全部动作，执行后可能控制一台或多台真实硬件并写入执行记录。',
    }
  }
  if (entry.method === 'DELETE') {
    return {
      title: '该请求会删除真实业务数据',
      description: '请确认目标 ID 与当前工作空间，删除操作不可恢复。',
    }
  }

  return {
    title: '该请求会写入真实业务数据',
    description: '执行后将修改当前工作空间数据，请核对目标对象和请求参数。',
  }
}

function validateRequiredParameters(
  entry: APIEndpointItem,
  pathParams: Record<string, string>,
  queryParams: Record<string, string>,
  headers: Record<string, string>,
  bodyText: string,
) {
  const parameterGroups = [
    { fields: entry.request_schema.path_params ?? [], values: pathParams },
    { fields: entry.request_schema.query_params ?? [], values: queryParams },
    { fields: entry.request_schema.headers ?? [], values: headers },
  ]
  for (const group of parameterGroups) {
    const missingField = group.fields.find((field) => field.required && !String(group.values[field.name] ?? '').trim())
    if (missingField) {
      return `请填写必填参数“${missingField.label}”`
    }
  }

  if (entry.request_schema.body_mode !== 'json') {
    return ''
  }

  let bodyObject: Record<string, unknown>
  try {
    const parsedBody = JSON.parse(bodyText || '{}') as unknown
    if (!parsedBody || Array.isArray(parsedBody) || typeof parsedBody !== 'object') {
      return '请求体必须是 JSON 对象'
    }
    bodyObject = parsedBody as Record<string, unknown>
  } catch {
    return '请求体 JSON 格式不正确'
  }

  const missingBodyField = (entry.request_schema.body_fields ?? []).find((field) => {
    if (!field.required) {
      return false
    }
    const value = bodyObject[field.name]
    return value === undefined || value === null || (typeof value === 'string' && !value.trim())
  })
  return missingBodyField ? `请填写请求体必填字段“${missingBodyField.label}”` : ''
}

// 合同第▲21条：API 在线调试工具必须支持目录选接口、参数编辑、执行请求与查看真实响应。
export function ApiDebuggerPage() {
  const { message, modal } = App.useApp()
  const location = useLocation()
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const routePreset = location.state as DebuggerRouteState | null
  const appliedRoutePresetRef = useRef('')
  const appliedRouteFieldsRef = useRef('')
  const catalogQuery = useQuery({
    queryKey: ['api-platform', 'rest'],
    queryFn: getAPIRESTCatalog,
    enabled: platformReachable,
  })
  const catalogUnavailable = !platformReachable || catalogQuery.isError
  const catalog = catalogUnavailable ? undefined : catalogQuery.data

  const [keyword, setKeyword] = useState('')
  const [group, setGroup] = useState<string>()
  const [businessCategory, setBusinessCategory] = useState<string>()
  const [selectedEntryId, setSelectedEntryId] = useState('')
  const [pathParams, setPathParams] = useState<Record<string, string>>({})
  const [queryParams, setQueryParams] = useState<Record<string, string>>({})
  const [headers, setHeaders] = useState<Record<string, string>>({})
  const [bodyText, setBodyText] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [result, setResult] = useState<APIDebuggerExecuteResult | null>(null)
  const [executionError, setExecutionError] = useState('')
  const [lastRequestSnapshot, setLastRequestSnapshot] = useState('')
  const [favorites, setFavorites] = useState<string[]>(() => safeParseArray(localStorage.getItem(DEBUGGER_FAVORITES_KEY)))
  const [recentEntries, setRecentEntries] = useState<string[]>(() => safeParseArray(localStorage.getItem(DEBUGGER_RECENT_KEY)))
  const [history, setHistory] = useState<DebuggerHistoryItem[]>(() => safeParseHistory(localStorage.getItem(DEBUGGER_HISTORY_KEY)))

  const filteredItems = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase()
    return (catalog?.items ?? []).filter((item) => {
      const matchesGroup = !group || item.group === group
      const matchesBusinessCategory = !businessCategory || item.business_category === businessCategory
      const matchesKeyword =
        !normalizedKeyword ||
        [item.name, item.path, item.description, item.group, item.business_category, item.tags.join(' ')]
          .join(' ')
          .toLowerCase()
          .includes(normalizedKeyword)

      return matchesGroup && matchesBusinessCategory && matchesKeyword
    })
  }, [businessCategory, catalog?.items, group, keyword])

  const selectedEntry = useMemo(() => {
    return filteredItems.find((item) => item.id === selectedEntryId) ?? catalog?.items?.find((item) => item.id === selectedEntryId) ?? null
  }, [catalog?.items, filteredItems, selectedEntryId])
  const isBaaSRoutePreset = Boolean(routePreset?.entryId?.startsWith('baas-records-'))
  const routePresetKey = `${location.key}:${routePreset?.entryId ?? ''}`
  const routePresetCollectionId = getRoutePresetCollectionId(routePreset)
  const routePresetRecordId = getRoutePresetRecordId(routePreset)

  useEffect(() => {
    if (!catalog?.items.length) {
      return
    }

    const presetEntryId = routePreset?.entryId
    const shouldApplyRoutePreset = Boolean(presetEntryId && appliedRoutePresetRef.current !== routePresetKey)
    if (shouldApplyRoutePreset && presetEntryId && catalog.items.some((item) => item.id === presetEntryId)) {
      setKeyword('')
      const presetEntry = catalog.items.find((item) => item.id === presetEntryId)
      setGroup(presetEntry?.group)
      setBusinessCategory(presetEntry?.business_category || undefined)
      setSelectedEntryId(presetEntryId)
      appliedRoutePresetRef.current = routePresetKey
      return
    }

    if (shouldApplyRoutePreset && isBaaSRoutePreset) {
      setKeyword('云端数据库')
      setGroup(catalog.groups.includes('BaaS服务层') ? 'BaaS服务层' : undefined)
      setBusinessCategory(catalog.business_categories.includes('数据查询') ? '数据查询' : undefined)
      appliedRoutePresetRef.current = routePresetKey
    }

    if (!selectedEntryId) {
      setSelectedEntryId(catalog.items.find((item) => item.can_execute)?.id ?? catalog.items[0].id)
    }
  }, [catalog?.business_categories, catalog?.groups, catalog?.items, isBaaSRoutePreset, routePreset?.entryId, routePresetKey, selectedEntryId])

  useEffect(() => {
    if (!selectedEntry) {
      return
    }

    const useRoutePreset = routePreset?.entryId === selectedEntry.id && appliedRouteFieldsRef.current !== routePresetKey
    const nextPathParams = {
      ...buildInitialFieldMap(selectedEntry.request_schema.path_params ?? []),
      ...(useRoutePreset ? normalizeRouteParams(routePreset?.pathParams) : {}),
    }
    const nextQueryParams = {
      ...buildInitialFieldMap(selectedEntry.request_schema.query_params ?? []),
      ...(useRoutePreset ? normalizeRouteParams(routePreset?.queryParams) : {}),
    }
    const nextHeaders = {
      ...buildInitialFieldMap(selectedEntry.request_schema.headers ?? []),
      ...(useRoutePreset ? normalizeRouteParams(routePreset?.headers) : {}),
    }
    let nextBodyText = useRoutePreset && routePreset?.bodyText !== undefined ? routePreset.bodyText : buildInitialBodyText(selectedEntry)

    if (selectedEntry.id.startsWith('baas-records-') && routePresetCollectionId) {
      if ('collectionId' in nextQueryParams) {
        nextQueryParams.collectionId = routePresetCollectionId
      }
      if ('id' in nextPathParams && routePresetRecordId) {
        nextPathParams.id = routePresetRecordId
      }
      if (selectedEntry.request_schema.body_mode === 'json') {
        nextBodyText = buildBodyTextWithCollectionId(nextBodyText, routePresetCollectionId)
      }
    }

    setPathParams(nextPathParams)
    setQueryParams(nextQueryParams)
    setHeaders(nextHeaders)
    setBodyText(nextBodyText)
    setResult(null)
    setExecutionError('')
    setLastRequestSnapshot('')
    if (useRoutePreset) {
      appliedRouteFieldsRef.current = routePresetKey
    }
  }, [routePreset?.bodyText, routePreset?.entryId, routePreset?.headers, routePreset?.pathParams, routePreset?.queryParams, routePresetCollectionId, routePresetKey, routePresetRecordId, selectedEntry])

  useEffect(() => {
    if (catalogUnavailable) {
      setResult(null)
      setExecutionError('')
      setLastRequestSnapshot('')
    }
  }, [catalogUnavailable])

  const favoriteCount = favorites.length
  const historyCount = history.length
  const currentEntryIsFavorite = selectedEntry ? favorites.includes(selectedEntry.id) : false
  const requestPreview = useMemo(() => {
    if (!selectedEntry) {
      return ''
    }

    return formatJson({
      entry_id: selectedEntry.id,
      method: selectedEntry.method,
      path: selectedEntry.path,
      path_params: compactRecord(pathParams),
      query_params: compactRecord(queryParams),
      headers: compactRecord(headers),
      body: tryParseBodyText(bodyText),
    })
  }, [bodyText, headers, pathParams, queryParams, selectedEntry])
  const pathParamFields = selectedEntry?.request_schema.path_params ?? []
  const queryParamFields = selectedEntry?.request_schema.query_params ?? []
  const headerFields = selectedEntry?.request_schema.headers ?? []
  const bodyFields = selectedEntry?.request_schema.body_fields ?? []
  const operationWarning = getOperationWarning(selectedEntry)

  const updateFieldValue = (
    setter: Dispatch<SetStateAction<Record<string, string>>>,
    fieldName: string,
    value: string,
  ) => {
    setter((currentValue) => ({
      ...currentValue,
      [fieldName]: value,
    }))
  }

  const syncFavorites = (nextFavorites: string[]) => {
    setFavorites(nextFavorites)
    localStorage.setItem(DEBUGGER_FAVORITES_KEY, JSON.stringify(nextFavorites))
  }

  const syncRecentEntries = (entryId: string) => {
    const nextRecentEntries = [entryId, ...recentEntries.filter((item) => item !== entryId)].slice(0, 6)
    setRecentEntries(nextRecentEntries)
    localStorage.setItem(DEBUGGER_RECENT_KEY, JSON.stringify(nextRecentEntries))
  }

  const syncHistory = (entry: APIEndpointItem, statusCode: number) => {
    const nextHistory = [
      {
        entryId: entry.id,
        name: entry.name,
        statusCode,
        createdAt: new Date().toLocaleString(),
      },
      ...history,
    ].slice(0, 10)
    setHistory(nextHistory)
    localStorage.setItem(DEBUGGER_HISTORY_KEY, JSON.stringify(nextHistory))
  }

  const handleToggleFavorite = () => {
    if (!selectedEntry) {
      return
    }

    if (favorites.includes(selectedEntry.id)) {
      syncFavorites(favorites.filter((item) => item !== selectedEntry.id))
      message.success('已取消收藏当前接口')
      return
    }

    syncFavorites([selectedEntry.id, ...favorites].slice(0, 12))
    message.success('已收藏当前接口')
  }

  const handleRestoreSample = () => {
    if (!selectedEntry) {
      return
    }

    setPathParams(buildInitialFieldMap(selectedEntry.request_schema.path_params ?? []))
    setQueryParams(buildInitialFieldMap(selectedEntry.request_schema.query_params ?? []))
    setHeaders(buildInitialFieldMap(selectedEntry.request_schema.headers ?? []))
    setBodyText(buildInitialBodyText(selectedEntry))
    setResult(null)
    setExecutionError('')
    setLastRequestSnapshot('')
    message.success('已恢复接口示例')
  }

  const executeRequest = async (confirmDangerousAction = false) => {
    if (!selectedEntry) {
      return
    }
    if (catalogUnavailable) {
      message.warning('平台服务暂不可达，当前无法执行 API 调试')
      return
    }

    setIsSubmitting(true)
    setResult(null)
    setExecutionError('')
    setLastRequestSnapshot(requestPreview)
    try {
      const response = await executeAPIDebugger({
        entry_id: selectedEntry.id,
        method: selectedEntry.method,
        path_params: pathParams,
        query_params: queryParams,
        headers,
        body_text: bodyText,
        confirm_dangerous_action: confirmDangerousAction,
      })
      setResult(response)
      setExecutionError(getDebuggerResultError(response))
      syncRecentEntries(selectedEntry.id)
      syncHistory(selectedEntry, response.status_code)
      if (response.success) {
        message.success('接口调试执行成功')
      } else {
        message.warning('接口已返回业务错误结果，可继续查看详情')
      }
    } catch (error) {
      const errorDescription = getRequestErrorDescription(error, '接口调试执行失败')
      setExecutionError(errorDescription)
      message.error(errorDescription)
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleExecute = () => {
    if (!selectedEntry) {
      message.warning('请先选择需要调试的接口')
      return
    }
    if (catalogUnavailable) {
      message.warning('平台服务暂不可达，当前无法执行 API 调试')
      return
    }

    const validationMessage = validateRequiredParameters(selectedEntry, pathParams, queryParams, headers, bodyText)
    if (validationMessage) {
      message.warning(validationMessage)
      return
    }

    if (!operationWarning) {
      void executeRequest()
      return
    }

    modal.confirm({
      title: operationWarning.title,
      content: (
        <Space direction="vertical" size={8}>
          <Typography.Text>{operationWarning.description}</Typography.Text>
          <Typography.Text code>{selectedEntry.method} {selectedEntry.path}</Typography.Text>
        </Space>
      ),
      okText: selectedEntry.method === 'DELETE' ? '确认删除' : '确认执行',
      cancelText: '取消',
      okButtonProps: { danger: selectedEntry.method === 'DELETE' || selectedEntry.id === 'devices-control' || selectedEntry.id === 'scenes-execute' },
      onOk: () => executeRequest(true),
    })
  }

  const renderFieldEditor = (
    title: string,
    fields: APIParameterField[],
    values: Record<string, string>,
    setter: Dispatch<SetStateAction<Record<string, string>>>,
  ) => {
    if (!fields.length) {
      return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={`当前接口无需配置${title}`} />
    }

    return (
      <div className="debugger-param-list">
        {fields.map((field) => (
          <div key={field.name} className="debugger-param-row">
            <div className="debugger-param-row__meta">
              <Space size={8} wrap>
                <Typography.Text strong>{field.label}</Typography.Text>
                <Tag>{field.name}</Tag>
                <Tag color={field.required ? 'error' : 'default'}>{field.required ? '必填' : '可选'}</Tag>
                {field.options?.length ? <Tag color="processing">枚举</Tag> : null}
              </Space>
              <Typography.Text type="secondary">
                {field.description || `请填写${field.label}`}
              </Typography.Text>
            </div>
            <div className="debugger-param-row__input">
              {field.options?.length ? (
                <Select
                  style={{ width: '100%' }}
                  value={values[field.name] || undefined}
                  placeholder={`请选择${field.label}`}
                  options={field.options.map((option) => ({ label: option, value: option }))}
                  onChange={(value) => updateFieldValue(setter, field.name, value)}
                />
              ) : (
                <Input
                  value={values[field.name] ?? ''}
                  placeholder={field.description || `请输入${field.label}`}
                  onChange={(event) => updateFieldValue(setter, field.name, event.target.value)}
                />
              )}
            </div>
          </div>
        ))}
      </div>
    )
  }

  return (
    <Space className="api-platform-page" direction="vertical" size={16} style={{ width: '100%' }}>
      {catalogQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="API 调试目录加载失败"
          description={getRequestErrorDescription(catalogQuery.error, '当前无法读取可调试接口注册目录。')}
          action={<Button onClick={() => void catalogQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <div className="table-summary">
        <StatisticCard statistic={{ title: 'REST接口数量', value: catalog?.items.length ?? '-', suffix: '个' }} />
        <StatisticCard statistic={{ title: '当前分组', value: selectedEntry?.group ?? '-', description: '统一来自注册中心目录' }} />
        <StatisticCard statistic={{ title: '收藏接口', value: favoriteCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '调试历史', value: historyCount, suffix: '条' }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="32%"
          title="接口目录"

          bodyStyle={{ paddingBlockEnd: 12 }}
        >
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Input
              value={keyword}
              placeholder="搜索接口名称 / 路径 / 说明"
              onChange={(event) => setKeyword(event.target.value)}
            />
            <Select
              allowClear
              value={group}
              placeholder="按分组筛选"
              options={(catalog?.groups ?? []).map((item) => ({ label: item, value: item }))}
              onChange={(value) => setGroup(value)}
            />
            <Select
              allowClear
              value={businessCategory}
              placeholder="按业务分类筛选"
              options={(catalog?.business_categories ?? []).map((item) => ({ label: item, value: item }))}
              onChange={(value) => setBusinessCategory(value)}
            />
            <List
              rowKey="id"
              locale={{ emptyText: catalogUnavailable ? '平台服务暂不可达，正在等待自动恢复' : catalogQuery.isLoading ? '接口目录加载中' : '暂无可调试接口' }}
              dataSource={filteredItems}
              renderItem={(item) => {
                const isFavorite = favorites.includes(item.id)
                const isRecent = recentEntries.includes(item.id)
                return (
                  <List.Item
                    className={`debugger-preset debugger-preset--compact ${item.id === selectedEntryId ? 'debugger-preset--active' : ''}`}
                    onClick={() => setSelectedEntryId(item.id)}
                  >
                    <div className="debugger-preset__body">
                      <div className="debugger-preset__main">
                        <div className="debugger-preset__compact-row">
                          <Tag color={getMethodTagColor(item.method)} bordered={false} className="debugger-method-tag">
                            {item.method}
                          </Tag>
                          <Typography.Text strong className="debugger-preset__compact-title" ellipsis={{ tooltip: item.name }}>
                            {item.name}
                          </Typography.Text>
                          <Typography.Text className="debugger-preset__compact-path" ellipsis={{ tooltip: item.path }}>
                            {item.path}
                          </Typography.Text>
                          <Space size={2} className="debugger-preset__compact-icons">
                            {!item.can_execute ? (
                              <Tooltip title={`当前角色缺少执行权限：${item.required_permissions.join(' / ')}`}>
                                <Tag bordered={false}>无执行权限</Tag>
                              </Tooltip>
                            ) : null}
                            {isFavorite ? (
                              <Tooltip title="已收藏">
                                <HeartFilled style={{ color: '#eb2f96' }} />
                              </Tooltip>
                            ) : null}
                            {isRecent ? (
                              <Tooltip title="最近调试">
                                <ClockCircleOutlined style={{ color: '#1677ff' }} />
                              </Tooltip>
                            ) : null}
                            <Tooltip title="复制接口路径">
                              <Button
                                type="text"
                                size="small"
                                icon={<CopyOutlined />}
                                onClick={(event) => {
                                  event.stopPropagation()
                                  void copyTextToClipboard(item.path).then((copied) => {
                                    if (copied) {
                                      message.success('接口路径已复制')
                                    } else {
                                      message.error('接口路径复制失败，请手动选择内容')
                                    }
                                  })
                                }}
                              />
                            </Tooltip>
                          </Space>
                        </div>
                      </div>
                    </div>
                  </List.Item>
                )
              }}
            />
          </Space>
        </ProCard>

        <ProCard
          colSpan="68%"
          title="请求配置区"
          extra={
            <Space size={8} wrap>
              <Tag color={selectedEntry?.status === 'available' ? 'success' : 'default'} bordered={false}>
                {selectedEntry?.status !== 'available'
                  ? '预留扩展'
                  : selectedEntry.can_execute
                    ? '当前可调试'
                    : '无执行权限'}
              </Tag>
              <Button
                icon={currentEntryIsFavorite ? <HeartFilled /> : <HeartOutlined />}
                onClick={handleToggleFavorite}
                disabled={!selectedEntry}
              >
                {currentEntryIsFavorite ? '取消收藏' : '加入收藏'}
              </Button>
            </Space>
          }
        >
          {selectedEntry ? (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <div className="debugger-config-summary">
                <div className="debugger-config-summary__main">
                  <Space size={8} wrap>
                    <Tag color={getMethodTagColor(selectedEntry.method)} bordered={false} className="debugger-method-tag">
                      {selectedEntry.method}
                    </Tag>
                    <HorizontalText value={selectedEntry.path} maxWidth={420} copyable strong />
                  </Space>
                  <Typography.Text type="secondary">
                    {selectedEntry.description}
                  </Typography.Text>
                </div>
                <Space size={[8, 8]} wrap>
                  <Tag bordered={false}>{selectedEntry.group}</Tag>
                  {selectedEntry.business_category ? (
                    <Tag color="processing" bordered={false}>{selectedEntry.business_category}</Tag>
                  ) : null}
                  <Tag color={selectedEntry.workspace_required ? 'gold' : 'default'} bordered={false}>
                    {selectedEntry.workspace_required ? '需工作空间' : '无需工作空间'}
                  </Tag>
                  <Tag bordered={false}>路径参数 {pathParamFields.length}</Tag>
                  <Tag bordered={false}>查询参数 {queryParamFields.length}</Tag>
                  <Tag bordered={false}>请求头 {headerFields.length}</Tag>
                  <Tag bordered={false}>Body 字段 {bodyFields.length}</Tag>
                </Space>
              </div>

              {operationWarning ? (
                <Alert
                  showIcon
                  type={selectedEntry.method === 'DELETE' || selectedEntry.id === 'devices-control' || selectedEntry.id === 'scenes-execute' ? 'warning' : 'info'}
                  message={operationWarning.title}
                  description={operationWarning.description}
                />
              ) : null}

              {!selectedEntry.can_execute ? (
                <Alert
                  showIcon
                  type="info"
                  message="当前账号无权执行此接口"
                  description={`所需权限：${selectedEntry.required_permissions.join(' / ')}`}
                />
              ) : null}

              <Tabs
                items={[
                  {
                    key: 'path-params',
                    label: `路径参数（${pathParamFields.length}）`,
                    children: renderFieldEditor('路径参数', pathParamFields, pathParams, setPathParams),
                  },
                  {
                    key: 'query-params',
                    label: `查询参数（${queryParamFields.length}）`,
                    children: renderFieldEditor('查询参数', queryParamFields, queryParams, setQueryParams),
                  },
                  {
                    key: 'headers',
                    label: `请求头（${headerFields.length}）`,
                    children: renderFieldEditor('请求头', headerFields, headers, setHeaders),
                  },
                  {
                    key: 'body',
                    label: selectedEntry.request_schema.body_mode === 'json' ? '请求体 JSON' : '请求体',
                    children: (
                      <Space direction="vertical" size={12} style={{ width: '100%' }}>
                        <Input.TextArea
                          rows={12}
                          value={bodyText}
                          placeholder={selectedEntry.request_schema.body_mode === 'json' ? '请输入 JSON 请求体' : '当前接口无需请求体'}
                          disabled={selectedEntry.request_schema.body_mode !== 'json'}
                          onChange={(event) => setBodyText(event.target.value)}
                        />
                        <CodePreview title="请求体示例" code={buildInitialBodyText(selectedEntry) || '// 当前接口没有默认请求体'} language="json" minHeight={160} maxHeight={280} theme="light" />
                      </Space>
                    ),
                  },
                  {
                    key: 'preview',
                    label: '请求预览',
                    children: <CodePreview title="当前请求快照" code={requestPreview} language="json" minHeight={220} maxHeight={420} theme="light" />,
                  },
                ]}
              />

              <Space size={8} wrap>
                <Button icon={<ReloadOutlined />} onClick={handleRestoreSample} disabled={!selectedEntry}>
                  恢复示例
                </Button>
                <Button
                  type="primary"
                  icon={<SendOutlined />}
                  loading={isSubmitting}
                  onClick={handleExecute}
                  disabled={catalogUnavailable || !selectedEntry?.can_execute || isSubmitting}
                >
                  {isWriteOperation(selectedEntry) ? '确认并执行' : '执行调试'}
                </Button>
              </Space>

              <div className="table-summary">
                <StatisticCard
                  statistic={{
                    title: '最近状态码',
                    value: result?.status_code ?? '--',
                    description: result ? (result.success ? '本次调用成功' : '本次调用返回业务错误') : '尚未执行调试',
                  }}
                />
                <StatisticCard
                  statistic={{
                    title: '执行耗时',
                    value: result?.duration_ms ?? '--',
                    suffix: result ? 'ms' : undefined,
                    description: result ? '来自在线调试执行器返回' : '尚未执行调试',
                  }}
                />
                <StatisticCard
                  statistic={{
                    title: '响应头数量',
                    value: result ? Object.keys(result.response_headers ?? {}).length : '--',
                    suffix: result ? '个' : undefined,
                    description: result ? '来自本次真实响应' : '尚未执行调试',
                  }}
                />
                <StatisticCard
                  statistic={{
                    title: '最近访问',
                    value: recentEntries.length,
                    suffix: '个',
                    description: '本地最近调试接口缓存',
                  }}
                />
              </div>

              <Space direction="vertical" size={16} style={{ width: '100%' }}>
                <div className="debugger-result-section">
                  <Typography.Title level={5} className="debugger-result-section__title">
                    执行结果
                  </Typography.Title>
                  {result || executionError ? (
                    <Tabs
                      className="debugger-result-tabs"
                      items={[
                        {
                          key: 'response-body',
                          label: '响应报文',
                          children: (
                            <CodePreview
                              title="响应报文"
                              code={formatJson(result?.response_body ?? { message: executionError })}
                              language="json"
                              minHeight={260}
                              maxHeight={460}
                              theme="light"
                            />
                          ),
                        },
                        {
                          key: 'response-headers',
                          label: '响应头',
                          children: (
                            <CodePreview
                              title="响应头"
                              code={formatJson(result?.response_headers ?? {})}
                              language="json"
                              minHeight={260}
                              maxHeight={460}
                              theme="light"
                            />
                          ),
                        },
                        {
                          key: 'request-details',
                          label: '请求详情',
                          children: (
                            <CodePreview
                              title="请求详情"
                              code={result ? formatJson(result.request_snapshot) : lastRequestSnapshot}
                              language="json"
                              minHeight={260}
                              maxHeight={460}
                              theme="light"
                            />
                          ),
                        },
                        {
                          key: 'curl',
                          label: 'cURL 命令',
                          children: (
                            <CodePreview
                              title="cURL 命令"
                              code={result?.curl_command ?? '# 本次请求未生成 cURL 命令'}
                              language="shell"
                              minHeight={260}
                              maxHeight={460}
                              theme="light"
                            />
                          ),
                        },
                        {
                          key: 'error-diagnosis',
                          label: '错误诊断',
                          children: executionError ? (
                            <Alert
                              showIcon
                              type="error"
                              message="本次调试未成功"
                              description={executionError}
                            />
                          ) : (
                            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="本次调试未发现错误" />
                          ),
                        },
                      ]}
                    />
                  ) : (
                    <Empty
                      image={Empty.PRESENTED_IMAGE_SIMPLE}
                      description="尚未执行请求，执行调试后可查看真实响应"
                    />
                  )}
                </div>

                <ProCard title="收藏与历史" className="debugger-history-card">
                  <Tabs
                    items={[
                      {
                        key: 'favorites',
                        label: `收藏接口（${favorites.length}）`,
                        children: favorites.length ? (
                          <List
                            size="small"
                            dataSource={favorites}
                            renderItem={(entryId) => {
                              const entry = catalog?.items.find((item) => item.id === entryId)
                              return (
                                <List.Item
                                  actions={[
                                    <Button key="open" type="link" icon={<StarOutlined />} onClick={() => entry && setSelectedEntryId(entry.id)}>
                                      打开
                                    </Button>,
                                  ]}
                                >
                                  <Space size={8} style={{ width: '100%' }}>
                                    {entry ? (
                                      <Tag color={getMethodTagColor(entry.method)} bordered={false} className="debugger-method-tag">
                                        {entry.method}
                                      </Tag>
                                    ) : null}
                                    <Typography.Text strong>{entry?.name ?? entryId}</Typography.Text>
                                    <Typography.Text type="secondary" ellipsis style={{ flex: 1 }}>
                                      {entry?.path ?? '目录中已不存在该接口'}
                                    </Typography.Text>
                                  </Space>
                                </List.Item>
                              )
                            }}
                          />
                        ) : (
                          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前还没有收藏接口" />
                        ),
                      },
                      {
                        key: 'history',
                        label: `调试历史（${history.length}）`,
                        children: history.length ? (
                          <List
                            size="small"
                            dataSource={history}
                            renderItem={(item) => (
                              <List.Item>
                                <Space size={8} style={{ width: '100%' }}>
                                  <Tag color={item.statusCode >= 200 && item.statusCode < 300 ? 'success' : 'error'} bordered={false}>
                                    {item.statusCode}
                                  </Tag>
                                  <Typography.Text strong>{item.name}</Typography.Text>
                                  <Typography.Text type="secondary">{item.createdAt}</Typography.Text>
                                </Space>
                              </List.Item>
                            )}
                          />
                        ) : (
                          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前还没有调试历史" />
                        ),
                      },
                    ]}
                  />
                </ProCard>
              </Space>
            </Space>
          ) : (
            <Empty description={catalogUnavailable ? '平台服务暂不可达，正在等待自动恢复' : catalogQuery.isLoading ? '接口详情加载中' : '请先从左侧选择一个接口'} />
          )}
        </ProCard>
      </ProCard>
    </Space>
  )
}
