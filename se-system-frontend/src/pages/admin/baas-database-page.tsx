import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
} from '@ant-design/icons'
import {
  ModalForm,
  ProCard,
  ProFormDigit,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
  StatisticCard,
} from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Descriptions, Empty, Form, Space, Tag, Typography } from 'antd'
import { useEffect, useMemo, useState } from 'react'

import { HorizontalText } from '../../components/common/horizontal-text'
import { getRequestErrorDescription } from '../../lib/request'
import {
  createBaaSCollection,
  createBaaSRecord,
  deleteBaaSCollection,
  deleteBaaSRecord,
  listBaaSCollections,
  listBaaSRecords,
  updateBaaSCollection,
  updateBaaSRecord,
} from '../../services/baas'
import type {
  BaaSCollectionItem,
  BaaSCollectionPayload,
  BaaSRecordItem,
  BaaSRecordPayload,
} from '../../types/api'

interface CollectionFilters {
  keyword: string
}

interface RecordFilters {
  keyword: string
}

interface PaginationState {
  current: number
  pageSize: number
}

const initialCollectionFilters: CollectionFilters = {
  keyword: '',
}

const initialRecordFilters: RecordFilters = {
  keyword: '',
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

function formatStorage(bytes?: number) {
  const value = bytes ?? 0

  if (value <= 0) {
    return '0 B'
  }

  if (value >= 1024 * 1024 * 1024) {
    return `${(value / (1024 * 1024 * 1024)).toFixed(2)} GB`
  }

  if (value >= 1024 * 1024) {
    return `${(value / (1024 * 1024)).toFixed(2)} MB`
  }

  if (value >= 1024) {
    return `${(value / 1024).toFixed(2)} KB`
  }

  return `${value} B`
}

function isValidJsonString(value?: string) {
  if (!value) {
    return false
  }

  try {
    JSON.parse(value)
    return true
  } catch {
    return false
  }
}

function prettifyJson(value?: string, fallback: string = '{\n  \n}') {
  if (!value) {
    return fallback
  }

  try {
    return JSON.stringify(JSON.parse(value), null, 2)
  } catch {
    return value
  }
}

export function BaaSDatabasePage() {
  const { message, modal } = App.useApp()
  const queryClient = useQueryClient()
  const [collectionForm] = Form.useForm<BaaSCollectionPayload>()
  const [recordForm] = Form.useForm<BaaSRecordPayload>()

  const [collectionFilters, setCollectionFilters] = useState(initialCollectionFilters)
  const [recordFilters, setRecordFilters] = useState(initialRecordFilters)
  const [collectionPagination, setCollectionPagination] = useState<PaginationState>({ current: 1, pageSize: 8 })
  const [recordPagination, setRecordPagination] = useState<PaginationState>({ current: 1, pageSize: 8 })
  const [selectedCollectionId, setSelectedCollectionId] = useState<number>()
  const [collectionModalOpen, setCollectionModalOpen] = useState(false)
  const [recordModalOpen, setRecordModalOpen] = useState(false)
  const [editingCollection, setEditingCollection] = useState<BaaSCollectionItem | null>(null)
  const [editingRecord, setEditingRecord] = useState<BaaSRecordItem | null>(null)

  const collectionsQuery = useQuery({
    queryKey: ['baas-collections', collectionFilters, collectionPagination],
    queryFn: () =>
      listBaaSCollections({
        page: collectionPagination.current,
        pageSize: collectionPagination.pageSize,
        keyword: collectionFilters.keyword,
      }),
  })

  const collectionItems = collectionsQuery.data?.items ?? []

  useEffect(() => {
    if (!collectionItems.length) {
      setSelectedCollectionId(undefined)
      return
    }

    if (!selectedCollectionId || !collectionItems.some((item) => item.id === selectedCollectionId)) {
      setSelectedCollectionId(collectionItems[0].id)
    }
  }, [collectionItems, selectedCollectionId])

  const activeCollection = useMemo(
    () => collectionItems.find((item) => item.id === selectedCollectionId) ?? null,
    [collectionItems, selectedCollectionId],
  )

  const recordsQuery = useQuery({
    queryKey: ['baas-records', selectedCollectionId, recordFilters, recordPagination],
    enabled: Boolean(selectedCollectionId),
    queryFn: () =>
      listBaaSRecords({
        collectionId: selectedCollectionId as number,
        page: recordPagination.current,
        pageSize: recordPagination.pageSize,
        keyword: recordFilters.keyword,
      }),
  })

  const createCollectionMutation = useMutation({
    mutationFn: (payload: BaaSCollectionPayload) => createBaaSCollection(payload),
    onSuccess: (collection) => {
      message.success('创建集合成功')
      setCollectionModalOpen(false)
      setEditingCollection(null)
      setSelectedCollectionId(collection.id)
      collectionForm.resetFields()
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建集合失败'))
    },
  })

  const updateCollectionMutation = useMutation({
    mutationFn: ({ collectionId, payload }: { collectionId: number; payload: BaaSCollectionPayload }) =>
      updateBaaSCollection(collectionId, payload),
    onSuccess: () => {
      message.success('保存集合成功')
      setCollectionModalOpen(false)
      setEditingCollection(null)
      collectionForm.resetFields()
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-records'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存集合失败'))
    },
  })

  const deleteCollectionMutation = useMutation({
    mutationFn: (collectionId: number) => deleteBaaSCollection(collectionId),
    onSuccess: (_, collectionId) => {
      message.success('删除集合成功')
      if (selectedCollectionId === collectionId) {
        setSelectedCollectionId(undefined)
        setRecordPagination((current) => ({ ...current, current: 1 }))
      }
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-records'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '删除集合失败'))
    },
  })

  const createRecordMutation = useMutation({
    mutationFn: (payload: BaaSRecordPayload) => createBaaSRecord(payload),
    onSuccess: () => {
      message.success('创建记录成功')
      setRecordModalOpen(false)
      setEditingRecord(null)
      recordForm.resetFields()
      void queryClient.invalidateQueries({ queryKey: ['baas-records'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建记录失败'))
    },
  })

  const updateRecordMutation = useMutation({
    mutationFn: ({ recordId, payload }: { recordId: number; payload: BaaSRecordPayload }) =>
      updateBaaSRecord(recordId, payload),
    onSuccess: () => {
      message.success('保存记录成功')
      setRecordModalOpen(false)
      setEditingRecord(null)
      recordForm.resetFields()
      void queryClient.invalidateQueries({ queryKey: ['baas-records'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存记录失败'))
    },
  })

  const deleteRecordMutation = useMutation({
    mutationFn: ({ recordId, collectionId }: { recordId: number; collectionId: number }) =>
      deleteBaaSRecord(recordId, collectionId),
    onSuccess: () => {
      message.success('删除记录成功')
      void queryClient.invalidateQueries({ queryKey: ['baas-records'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-collections'] })
      void queryClient.invalidateQueries({ queryKey: ['baas-summary'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '删除记录失败'))
    },
  })

  const openCreateCollectionModal = () => {
    setEditingCollection(null)
    collectionForm.setFieldsValue({
      name: '',
      collection_code: '',
      description: '',
      schema_json: '{\n  "fields": []\n}',
      storage_quota_gb: 10,
    })
    setCollectionModalOpen(true)
  }

  const openEditCollectionModal = (record: BaaSCollectionItem) => {
    setEditingCollection(record)
    collectionForm.setFieldsValue({
      name: record.name,
      collection_code: record.collection_code,
      description: record.description,
      schema_json: prettifyJson(record.schema_json, '{\n  "fields": []\n}'),
      storage_quota_gb: record.storage_quota_gb,
    })
    setCollectionModalOpen(true)
  }

  const openCreateRecordModal = () => {
    if (!activeCollection) {
      message.warning('请先选择集合后再新增记录')
      return
    }

    setEditingRecord(null)
    recordForm.setFieldsValue({
      collection_id: activeCollection.id,
      record_key: '',
      title: '',
      payload_json: '{\n  \n}',
    })
    setRecordModalOpen(true)
  }

  const openEditRecordModal = (record: BaaSRecordItem) => {
    setEditingRecord(record)
    recordForm.setFieldsValue({
      collection_id: record.collection_id,
      record_key: record.record_key,
      title: record.title,
      payload_json: prettifyJson(record.payload_json),
    })
    setRecordModalOpen(true)
  }

  const handleDeleteCollection = (record: BaaSCollectionItem) => {
    modal.confirm({
      title: '确认删除集合',
      content: `集合“${record.name}”删除后不可恢复，请确认。`,
      okText: '确认删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        await deleteCollectionMutation.mutateAsync(record.id)
      },
    })
  }

  const handleDeleteRecord = (record: BaaSRecordItem) => {
    modal.confirm({
      title: '确认删除记录',
      content: `记录“${record.title}”删除后不可恢复，请确认。`,
      okText: '确认删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        await deleteRecordMutation.mutateAsync({
          recordId: record.id,
          collectionId: record.collection_id,
        })
      },
    })
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '集合总数', value: collectionsQuery.data?.summary.collection_count ?? 0, suffix: '个' }} />
        <StatisticCard statistic={{ title: '记录总数', value: collectionsQuery.data?.summary.record_count ?? 0, suffix: '条' }} />
        <StatisticCard statistic={{ title: '已用容量', value: formatStorage(collectionsQuery.data?.summary.used_storage_bytes ?? 0) }} />
        <StatisticCard
          statistic={{
            title: '数据库容量',
            value: `${collectionsQuery.data?.summary.database_capacity_gb ?? 10}GB`,
          }}
        />
      </div>

      <ProCard title="结构化数据库管理" bordered>
        <Typography.Text type="secondary">
          支持集合与记录的真实查询、创建、编辑、删除，选中左侧集合后自动联动右侧记录区。
        </Typography.Text>
      </ProCard>

      {collectionsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="集合列表加载失败"
          description={getRequestErrorDescription(collectionsQuery.error, '当前无法获取集合列表，请稍后重试。')}
        />
      ) : null}

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: '执行查询', resetText: '重置条件' } }}
          onFinish={async (values) => {
            setCollectionFilters({ keyword: values.collectionKeyword ?? '' })
            setRecordFilters({ keyword: values.recordKeyword ?? '' })
            setCollectionPagination((current) => ({ ...current, current: 1 }))
            setRecordPagination((current) => ({ ...current, current: 1 }))
            return true
          }}
          onReset={async () => {
            setCollectionFilters(initialCollectionFilters)
            setRecordFilters(initialRecordFilters)
            setCollectionPagination((current) => ({ ...current, current: 1 }))
            setRecordPagination((current) => ({ ...current, current: 1 }))
            return true
          }}
        >
          <ProFormText name="collectionKeyword" label="集合检索" placeholder="集合名称 / 集合编码" />
          <ProFormText name="recordKeyword" label="记录检索" placeholder="记录标题 / 记录键" />
        </QueryFilter>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="42%"
          title="集合列表"
          extra={
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreateCollectionModal}>
              新建集合
            </Button>
          }
        >
          <ProTable<BaaSCollectionItem>
            rowKey="id"
            search={false}
            options={false}
            dataSource={collectionItems}
            loading={collectionsQuery.isLoading}
            locale={{ emptyText: <Empty description="暂无集合" /> }}
            pagination={{
              current: collectionPagination.current,
              pageSize: collectionPagination.pageSize,
              total: collectionsQuery.data?.total ?? 0,
              position: ['bottomRight'],
              onChange: (page, pageSize) => setCollectionPagination({ current: page, pageSize }),
            }}
            rowClassName={(record) => (record.id === selectedCollectionId ? 'ant-table-row-selected' : '')}
            onRow={(record) => ({
              onClick: () => {
                setSelectedCollectionId(record.id)
                setRecordPagination((current) => ({ ...current, current: 1 }))
              },
            })}
            columns={[
              {
                title: '集合名称',
                dataIndex: 'name',
                width: 180,
                render: (_, record) => (
                  <Space direction="vertical" size={0}>
                    <Button type="link" style={{ paddingInline: 0 }} onClick={() => setSelectedCollectionId(record.id)}>
                      {record.name}
                    </Button>
                    <Typography.Text type="secondary">{record.description || '暂无说明'}</Typography.Text>
                  </Space>
                ),
              },
              {
                title: '集合编码',
                dataIndex: 'collection_code',
                width: 160,
                render: (_, record) => <HorizontalText value={record.collection_code} copyable maxWidth={140} />,
              },
              {
                title: '记录数',
                dataIndex: 'record_count',
                width: 90,
              },
              {
                title: '已用容量',
                dataIndex: 'used_storage_bytes',
                width: 120,
                render: (_, record) => formatStorage(record.used_storage_bytes),
              },
              {
                title: '操作',
                key: 'option',
                width: 140,
                render: (_, record) => (
                  <Space size={8}>
                    <Button
                      type="link"
                      icon={<EditOutlined />}
                      onClick={(event) => {
                        event.stopPropagation()
                        openEditCollectionModal(record)
                      }}
                    >
                      编辑
                    </Button>
                    <Button
                      type="link"
                      danger
                      icon={<DeleteOutlined />}
                      onClick={(event) => {
                        event.stopPropagation()
                        handleDeleteCollection(record)
                      }}
                    >
                      删除
                    </Button>
                  </Space>
                ),
              },
            ]}
          />
        </ProCard>

        <ProCard
          colSpan="58%"
          title={activeCollection ? `记录列表｜${activeCollection.name}` : '记录列表'}
          extra={
            <Button type="primary" icon={<PlusOutlined />} disabled={!activeCollection} onClick={openCreateRecordModal}>
              新建记录
            </Button>
          }
        >
          {recordsQuery.isError ? (
            <Alert
              style={{ marginBottom: 16 }}
              showIcon
              type="error"
              message="记录列表加载失败"
              description={getRequestErrorDescription(recordsQuery.error, '当前无法获取记录列表，请稍后重试。')}
            />
          ) : null}

          {activeCollection ? (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <Descriptions size="small" column={2} bordered>
                <Descriptions.Item label="集合编码">
                  <HorizontalText value={activeCollection.collection_code} copyable maxWidth={220} />
                </Descriptions.Item>
                <Descriptions.Item label="记录总数">{recordsQuery.data?.total ?? activeCollection.record_count}</Descriptions.Item>
                <Descriptions.Item label="配额">{activeCollection.storage_quota_gb} GB</Descriptions.Item>
                <Descriptions.Item label="已用容量">{formatStorage(activeCollection.used_storage_bytes)}</Descriptions.Item>
                <Descriptions.Item label="更新时间">{formatDateTime(activeCollection.updated_at)}</Descriptions.Item>
                <Descriptions.Item label="集合说明">{activeCollection.description || '暂无说明'}</Descriptions.Item>
              </Descriptions>

              <ProTable<BaaSRecordItem>
                rowKey="id"
                search={false}
                options={false}
                dataSource={recordsQuery.data?.items ?? []}
                loading={recordsQuery.isLoading}
                locale={{ emptyText: <Empty description="当前集合暂无记录" /> }}
                pagination={{
                  current: recordPagination.current,
                  pageSize: recordPagination.pageSize,
                  total: recordsQuery.data?.total ?? 0,
                  position: ['bottomRight'],
                  onChange: (page, pageSize) => setRecordPagination({ current: page, pageSize }),
                }}
                scroll={{ x: 'max-content' }}
                columns={[
                  {
                    title: '标题',
                    dataIndex: 'title',
                    width: 220,
                    render: (_, record) => <HorizontalText value={record.title} strong maxWidth={200} />,
                  },
                  {
                    title: '记录键',
                    dataIndex: 'record_key',
                    width: 180,
                    render: (_, record) => <HorizontalText value={record.record_key} copyable maxWidth={160} />,
                  },
                  {
                    title: '负载大小',
                    dataIndex: 'payload_size',
                    width: 110,
                    render: (_, record) => formatStorage(record.payload_size),
                  },
                  {
                    title: '更新时间',
                    dataIndex: 'updated_at',
                    width: 180,
                    render: (_, record) => formatDateTime(record.updated_at),
                  },
                  {
                    title: '负载预览',
                    dataIndex: 'payload_json',
                    width: 220,
                    render: (_, record) => {
                      const preview = prettifyJson(record.payload_json).replace(/\s+/g, ' ')
                      return <HorizontalText value={preview} maxWidth={200} />
                    },
                  },
                  {
                    title: '操作',
                    key: 'option',
                    width: 140,
                    fixed: 'right',
                    render: (_, record) => (
                      <Space size={8}>
                        <Button type="link" icon={<EditOutlined />} onClick={() => openEditRecordModal(record)}>
                          编辑
                        </Button>
                        <Button type="link" danger icon={<DeleteOutlined />} onClick={() => handleDeleteRecord(record)}>
                          删除
                        </Button>
                      </Space>
                    ),
                  },
                ]}
                expandable={{
                  expandedRowRender: (record) => (
                    <ProCard type="inner" title="记录 JSON" bodyStyle={{ paddingBlock: 12 }}>
                      <Typography.Paragraph
                        style={{ marginBottom: 0, whiteSpace: 'pre-wrap', fontFamily: 'monospace' }}
                      >
                        {prettifyJson(record.payload_json)}
                      </Typography.Paragraph>
                    </ProCard>
                  ),
                }}
              />

              <ProCard type="inner" title="集合结构 Schema">
                <Typography.Paragraph style={{ marginBottom: 0, whiteSpace: 'pre-wrap', fontFamily: 'monospace' }}>
                  {prettifyJson(activeCollection.schema_json, '{\n  "fields": []\n}')}
                </Typography.Paragraph>
              </ProCard>
            </Space>
          ) : (
            <Empty description="请先选择左侧集合" />
          )}
        </ProCard>
      </ProCard>

      <ModalForm<BaaSCollectionPayload>
        title={editingCollection ? '编辑集合' : '新建集合'}
        open={collectionModalOpen}
        form={collectionForm}
        width={640}
        modalProps={{
          destroyOnClose: true,
          onCancel: () => {
            setCollectionModalOpen(false)
            setEditingCollection(null)
            collectionForm.resetFields()
          },
        }}
        onFinish={async (values) => {
          const payload: BaaSCollectionPayload = {
            name: values.name.trim(),
            collection_code: values.collection_code?.trim(),
            description: values.description?.trim(),
            schema_json: values.schema_json,
            storage_quota_gb: values.storage_quota_gb,
          }

          if (editingCollection) {
            await updateCollectionMutation.mutateAsync({ collectionId: editingCollection.id, payload })
          } else {
            await createCollectionMutation.mutateAsync(payload)
          }

          return true
        }}
      >
        <ProFormText
          name="name"
          label="集合名称"
          rules={[{ required: true, message: '请输入集合名称' }]}
        />
        <ProFormText
          name="collection_code"
          label="集合编码"
          extra="建议使用英文字母、数字和下划线，便于 API 调用。"
          rules={[{ required: true, message: '请输入集合编码' }]}
        />
        <ProFormDigit
          name="storage_quota_gb"
          label="存储配额(GB)"
          min={1}
          max={1024}
          fieldProps={{ precision: 0 }}
          rules={[{ required: true, message: '请输入存储配额' }]}
        />
        <ProFormTextArea name="description" label="集合说明" fieldProps={{ rows: 3 }} />
        <ProFormTextArea
          name="schema_json"
          label="结构定义 JSON"
          fieldProps={{ rows: 10 }}
          rules={[
            { required: true, message: '请输入结构定义 JSON' },
            {
              validator: async (_rule: unknown, value?: string) => {
                if (!isValidJsonString(value)) {
                  throw new Error('请输入合法的 JSON 内容')
                }
              },
            },
          ]}
        />
      </ModalForm>

      <ModalForm<BaaSRecordPayload>
        title={editingRecord ? '编辑记录' : '新建记录'}
        open={recordModalOpen}
        form={recordForm}
        width={640}
        modalProps={{
          destroyOnClose: true,
          onCancel: () => {
            setRecordModalOpen(false)
            setEditingRecord(null)
            recordForm.resetFields()
          },
        }}
        onFinish={async (values) => {
          const payload: BaaSRecordPayload = {
            collection_id: activeCollection?.id ?? values.collection_id,
            record_key: values.record_key?.trim(),
            title: values.title.trim(),
            payload_json: values.payload_json,
          }

          if (!payload.collection_id) {
            message.warning('请先选择集合后再保存记录')
            return false
          }

          if (editingRecord) {
            await updateRecordMutation.mutateAsync({ recordId: editingRecord.id, payload })
          } else {
            await createRecordMutation.mutateAsync(payload)
          }

          return true
        }}
      >
        <ProFormText
          name="title"
          label="记录标题"
          rules={[{ required: true, message: '请输入记录标题' }]}
        />
        <ProFormText name="record_key" label="记录键" extra="不填写时由后端自动生成。" />
        <ProFormText
          name="collection_id"
          label="所属集合 ID"
          readonly
          initialValue={activeCollection?.id}
          fieldProps={{ value: activeCollection?.id }}
        />
        <ProFormTextArea
          name="payload_json"
          label="记录 JSON"
          fieldProps={{ rows: 12 }}
          rules={[
            { required: true, message: '请输入记录 JSON' },
            {
              validator: async (_rule: unknown, value?: string) => {
                if (!isValidJsonString(value)) {
                  throw new Error('请输入合法的 JSON 内容')
                }
              },
            },
          ]}
        />
      </ModalForm>

      <Tag color="processing">当前集合：{activeCollection?.name ?? '未选择'}</Tag>
    </Space>
  )
}
