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
import { App, Button, Empty, Input, List, Select, Space, Tabs, Tag, Typography } from 'antd'
import type { Dispatch, SetStateAction } from 'react'
import { useEffect, useMemo, useState } from 'react'
import { useLocation } from 'react-router-dom'

import { CodePreview } from '../../components/common/code-preview'
import { HorizontalText } from '../../components/common/horizontal-text'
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

function compactRecord(record: Record<string, string>) {
  return Object.fromEntries(Object.entries(record).filter(([, value]) => String(value ?? '').trim() !== ''))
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

// 合同第▲21条：API 在线调试工具必须支持目录选接口、参数编辑、执行请求与查看真实响应。
export function ApiDebuggerPage() {
  const { message } = App.useApp()
  const location = useLocation()
  const catalogQuery = useQuery({
    queryKey: ['api-platform', 'rest'],
    queryFn: getAPIRESTCatalog,
  })
  const catalog = catalogQuery.data

  const [keyword, setKeyword] = useState('')
  const [group, setGroup] = useState<string>()
  const [selectedEntryId, setSelectedEntryId] = useState('')
  const [pathParams, setPathParams] = useState<Record<string, string>>({})
  const [queryParams, setQueryParams] = useState<Record<string, string>>({})
  const [headers, setHeaders] = useState<Record<string, string>>({})
  const [bodyText, setBodyText] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [result, setResult] = useState<APIDebuggerExecuteResult | null>(null)
  const [favorites, setFavorites] = useState<string[]>(() => safeParseArray(localStorage.getItem(DEBUGGER_FAVORITES_KEY)))
  const [recentEntries, setRecentEntries] = useState<string[]>(() => safeParseArray(localStorage.getItem(DEBUGGER_RECENT_KEY)))
  const [history, setHistory] = useState<DebuggerHistoryItem[]>(() => safeParseHistory(localStorage.getItem(DEBUGGER_HISTORY_KEY)))

  const filteredItems = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase()
    return (catalog?.items ?? []).filter((item) => {
      const matchesGroup = !group || item.group === group
      const matchesKeyword =
        !normalizedKeyword ||
        [item.name, item.path, item.description, item.group, item.tags.join(' ')].join(' ').toLowerCase().includes(normalizedKeyword)

      return matchesGroup && matchesKeyword
    })
  }, [catalog?.items, group, keyword])

  const selectedEntry = useMemo(() => {
    return filteredItems.find((item) => item.id === selectedEntryId) ?? catalog?.items?.find((item) => item.id === selectedEntryId) ?? null
  }, [catalog?.items, filteredItems, selectedEntryId])

  useEffect(() => {
    if (!catalog?.items.length) {
      return
    }

    const presetEntryId = (location.state as { entryId?: string } | null)?.entryId
    if (presetEntryId && catalog.items.some((item) => item.id === presetEntryId)) {
      setSelectedEntryId(presetEntryId)
      return
    }

    if (!selectedEntryId) {
      setSelectedEntryId(catalog.items[0].id)
    }
  }, [catalog?.items, location.state, selectedEntryId])

  useEffect(() => {
    if (!selectedEntry) {
      return
    }

    setPathParams(buildInitialFieldMap(selectedEntry.request_schema.path_params ?? []))
    setQueryParams(buildInitialFieldMap(selectedEntry.request_schema.query_params ?? []))
    setHeaders(buildInitialFieldMap(selectedEntry.request_schema.headers ?? []))
    setBodyText(buildInitialBodyText(selectedEntry))
    setResult(null)
  }, [selectedEntry?.id])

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
    message.success('已恢复接口示例')
  }

  const handleExecute = async () => {
    if (!selectedEntry) {
      message.warning('请先选择需要调试的接口')
      return
    }

    setIsSubmitting(true)
    try {
      const response = await executeAPIDebugger({
        entry_id: selectedEntry.id,
        method: selectedEntry.method,
        path_params: pathParams,
        query_params: queryParams,
        headers,
        body_text: bodyText,
      })
      setResult(response)
      syncRecentEntries(selectedEntry.id)
      syncHistory(selectedEntry, response.status_code)
      if (response.success) {
        message.success('接口调试执行成功')
      } else {
        message.warning('接口已返回业务错误结果，可继续查看详情')
      }
    } catch (error) {
      message.error(error instanceof Error ? error.message : '接口调试执行失败')
    } finally {
      setIsSubmitting(false)
    }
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
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: 'REST接口数量', value: catalog?.items.length ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '当前分组', value: selectedEntry?.group ?? '-', description: '统一来自注册中心目录' }} />
        <StatisticCard statistic={{ title: '收藏接口', value: favoriteCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '调试历史', value: historyCount, suffix: '条' }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="26%"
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
            <List
              rowKey="id"
              locale={{ emptyText: catalogQuery.isLoading ? '接口目录加载中' : '暂无可调试接口' }}
              dataSource={filteredItems}
              renderItem={(item) => {
                const isFavorite = favorites.includes(item.id)
                const isRecent = recentEntries.includes(item.id)
                return (
                  <List.Item
                    className={`debugger-preset ${item.id === selectedEntryId ? 'debugger-preset--active' : ''}`}
                    onClick={() => setSelectedEntryId(item.id)}
                  >
                    <div className="debugger-preset__body">
                      <div className="debugger-preset__main">
                        <Space direction="vertical" size={10} style={{ width: '100%' }}>
                          <Space size={8} wrap className="debugger-preset__title-row">
                            <Typography.Text strong>{item.name}</Typography.Text>
                            {isFavorite ? <HeartFilled style={{ color: '#eb2f96' }} /> : null}
                            {isRecent ? <ClockCircleOutlined style={{ color: '#1677ff' }} /> : null}
                          </Space>
                          <div className="debugger-preset__path-row">
                            <Typography.Text code className="debugger-preset__path-text">
                              {item.path}
                            </Typography.Text>
                            <Button
                              type="text"
                              size="small"
                              icon={<CopyOutlined />}
                              onClick={(event) => {
                                event.stopPropagation()
                                navigator.clipboard.writeText(item.path)
                                message.success('接口路径已复制')
                              }}
                            />
                          </div>
                          <Space size={[6, 6]} wrap className="debugger-preset__meta-row">
                            <Tag color={item.method === 'GET' ? 'blue' : item.method === 'POST' ? 'green' : 'purple'}>
                              {item.method}
                            </Tag>
                            {item.workspace_required ? <Tag color="gold">需工作空间</Tag> : null}
                          </Space>
                        </Space>
                      </div>
                    </div>
                  </List.Item>
                )
              }}
            />
          </Space>
        </ProCard>

        <ProCard
          colSpan="74%"
          title="请求配置区"
          extra={
            <Space size={8} wrap>
              <Tag color={selectedEntry?.status === 'available' ? 'success' : 'default'}>
                {selectedEntry?.status === 'available' ? '当前可调试' : '预留扩展'}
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
                    <Tag color="blue">{selectedEntry.method}</Tag>
                    <HorizontalText value={selectedEntry.path} maxWidth={420} copyable strong />
                  </Space>
                  <Typography.Text type="secondary">
                    {selectedEntry.description}
                  </Typography.Text>
                </div>
                <Space size={[8, 8]} wrap>
                  <Tag>{selectedEntry.group}</Tag>
                  <Tag color={selectedEntry.workspace_required ? 'gold' : 'default'}>
                    {selectedEntry.workspace_required ? '需工作空间' : '无需工作空间'}
                  </Tag>
                  <Tag>路径参数 {pathParamFields.length}</Tag>
                  <Tag>查询参数 {queryParamFields.length}</Tag>
                  <Tag>请求头 {headerFields.length}</Tag>
                  <Tag>Body 字段 {bodyFields.length}</Tag>
                </Space>
              </div>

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
                        <CodePreview title="请求体示例" code={buildInitialBodyText(selectedEntry) || '// 当前接口没有默认请求体'} language="json" minHeight={160} maxHeight={280} />
                      </Space>
                    ),
                  },
                  {
                    key: 'preview',
                    label: '请求预览',
                    children: <CodePreview title="当前请求快照" code={requestPreview} language="json" minHeight={220} maxHeight={420} />,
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
                  onClick={() => void handleExecute()}
                  disabled={!selectedEntry}
                >
                  执行调试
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
                    value: result?.duration_ms ?? 0,
                    suffix: 'ms',
                    description: '来自在线调试执行器返回',
                  }}
                />
                <StatisticCard
                  statistic={{
                    title: '响应头数量',
                    value: Object.keys(result?.response_headers ?? {}).length,
                    suffix: '个',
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

              <ProCard split="vertical" gutter={16}>
                <ProCard colSpan="62%" title="执行结果">
                  <Space direction="vertical" size={16} style={{ width: '100%' }}>
                    <CodePreview
                      title="响应报文"
                      code={result ? formatJson(result.response_body) : selectedEntry.response_example}
                      language="json"
                      minHeight={220}
                      maxHeight={420}
                    />
                    <CodePreview
                      title="响应头"
                      code={formatJson(result?.response_headers ?? {})}
                      language="json"
                      minHeight={160}
                      maxHeight={320}
                    />
                    <CodePreview
                      title="cURL 命令"
                      code={result?.curl_command ?? '// 执行调试后将生成 curl 命令'}
                      language="shell"
                      minHeight={140}
                      maxHeight={280}
                    />
                  </Space>
                </ProCard>

                <ProCard colSpan="38%" title="收藏与历史">
                  <Space direction="vertical" size={16} style={{ width: '100%' }}>
                    <div>
                      <Typography.Text strong>收藏接口</Typography.Text>
                      {favorites.length ? (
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
                                <Space direction="vertical" size={2} style={{ width: '100%' }}>
                                  <Typography.Text>{entry?.name ?? entryId}</Typography.Text>
                                  <Typography.Text type="secondary">{entry?.path ?? '目录中已不存在该接口'}</Typography.Text>
                                </Space>
                              </List.Item>
                            )
                          }}
                        />
                      ) : (
                        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前还没有收藏接口" />
                      )}
                    </div>

                    <div>
                      <Typography.Text strong>调试历史</Typography.Text>
                      {history.length ? (
                        <List
                          size="small"
                          dataSource={history}
                          renderItem={(item) => (
                            <List.Item>
                              <Space direction="vertical" size={2} style={{ width: '100%' }}>
                                <Space size={8} wrap>
                                  <Tag color={item.statusCode >= 200 && item.statusCode < 300 ? 'success' : 'error'}>
                                    {item.statusCode}
                                  </Tag>
                                  <Typography.Text>{item.name}</Typography.Text>
                                </Space>
                                <Typography.Text type="secondary">{item.createdAt}</Typography.Text>
                              </Space>
                            </List.Item>
                          )}
                        />
                      ) : (
                        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前还没有调试历史" />
                      )}
                    </div>
                  </Space>
                </ProCard>
              </ProCard>
            </Space>
          ) : (
            <Empty description={catalogQuery.isLoading ? '接口详情加载中' : '请先从左侧选择一个接口'} />
          )}
        </ProCard>
      </ProCard>
    </Space>
  )
}
