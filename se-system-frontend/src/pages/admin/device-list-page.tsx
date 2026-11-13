import { DrawerForm, ProDescriptions, ProFormSelect, ProFormText, ProFormTextArea, ProTable, StatisticCard } from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, App, Button, Drawer, Empty, Popconfirm, Segmented, Space, Tag, Tooltip, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'
import { useSearchParams } from 'react-router-dom'

import { hasPermission } from '../../lib/permissions'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { listDeviceGateways, listDeviceModels } from '../../services/device-management'
import { controlDevice, createDevice, deleteDevice, getDevice, listDevices, updateDevice } from '../../services/devices'
import { useAuthStore } from '../../stores/auth-store'
import type { DeviceControlCommand, DeviceItem, DevicePayload } from '../../types/api'
import { StandardFilterCard } from '../../components/common/standard-filter-card'
import {
  isLiveDeviceStatus,
  mergeDevicesWithRealtime,
  useDeviceStatusChannel,
} from '../../features/devices/realtime'

interface DeviceFilters {
  keyword: string
  category: string
  status: string
}

interface DevicePagination {
  current: number
  pageSize: number
}

type DeviceSourceScope = 'real' | 'sample' | 'all'
type DeviceWithRealtime = DeviceItem & {
  reported_at?: string
  status_source?: string
}

const initialFilters: DeviceFilters = {
  keyword: '',
  category: '',
  status: '',
}

const basicControlActions: Array<{ command: DeviceControlCommand; label: string; danger?: boolean }> = [
  { command: 'turn_on', label: '开启' },
  { command: 'turn_off', label: '关闭' },
]

const EMPTY_DEVICES: DeviceItem[] = []
function isRealDevice(device: DeviceItem) {
  return device.source_kind === 'real'
}

function renderDeviceSource(device: DeviceItem) {
  if (!isRealDevice(device)) {
    return <Tag>平台样例</Tag>
  }

	return device.control_supported
    ? <Tag color="success">真实设备</Tag>
	: <Tag color="processing">只读实体</Tag>
}

function deviceSupportsControl(device: DeviceItem) {
	return device.control_supported
}

function renderStatus(device: DeviceWithRealtime) {
  if (!isRealDevice(device)) {
    return <Tag color="default">样例记录</Tag>
  }

  const statusLabel = device.status === 'online'
    ? '在线'
    : device.status === 'disabled'
      ? '停用'
      : '离线'

  if (!isLiveDeviceStatus(device.status_source)) {
    return (
      <Space size={4} wrap={false}>
        <Tag>{`历史${statusLabel}`}</Tag>
        <Tag>快照</Tag>
      </Space>
    )
  }

  return (
    <Space size={4} wrap={false}>
      <Tag color={device.status === 'online' ? 'success' : device.status === 'offline' ? 'warning' : 'default'}>
        {statusLabel}
      </Tag>
      <Tag color="success">实时</Tag>
    </Space>
  )
}

function getControlDisabledReason(
  device: DeviceWithRealtime,
  canManageDevices: boolean,
  platformReachable: boolean,
) {
  if (!platformReachable) {
    return '平台服务暂不可达，当前无法执行设备控制'
  }
  if (!canManageDevices || !device.control_available) {
    return '当前账号没有该设备的控制权限'
  }
  if (!isLiveDeviceStatus(device.status_source)) {
    return '当前未取得现场实时状态，暂不可执行控制'
  }
  return ''
}

function formatDateTime(value?: string | null) {
  return value ? new Date(value).toLocaleString('zh-CN') : '-'
}

export function DeviceListPage() {
  const queryClient = useQueryClient()
  const { message } = App.useApp()
  const [searchParams, setSearchParams] = useSearchParams()
  const user = useAuthStore((state) => state.user)
  const accessToken = useAuthStore((state) => state.accessToken)
  const canManageDevices = hasPermission(user, 'device.manage')
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const sourceParam = searchParams.get('source')
  const sourceScope: DeviceSourceScope = sourceParam === 'sample' || sourceParam === 'all' ? sourceParam : 'real'
  const gatewayCode = searchParams.get('gatewayCode') ?? ''
  const [filters, setFilters] = useState<DeviceFilters>(initialFilters)
  const [pagination, setPagination] = useState<DevicePagination>({
    current: 1,
    pageSize: 10,
  })

  const devicesQuery = useQuery({
    queryKey: ['device-list', sourceScope, gatewayCode, filters, pagination],
    queryFn: () =>
      listDevices({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        category: filters.category,
        status: filters.status,
        sourceScope,
        gatewayCode: gatewayCode || undefined,
      }),
    enabled: platformReachable,
  })

  const devicesUnavailable = !platformReachable || devicesQuery.isError
  const items = devicesUnavailable ? EMPTY_DEVICES : devicesQuery.data?.items ?? EMPTY_DEVICES
  const { realtimeState } = useDeviceStatusChannel(platformReachable ? accessToken : null)
  const displayedItems = useMemo(
    () => mergeDevicesWithRealtime(items, realtimeState),
    [items, realtimeState],
  )
  const [editingDevice, setEditingDevice] = useState<DeviceItem | null>(null)
  const [detailDeviceId, setDetailDeviceId] = useState<number | null>(null)

  const modelsQuery = useQuery({
    queryKey: ['device-models', 'device-form-options'],
    queryFn: () => listDeviceModels({ page: 1, pageSize: 100 }),
    enabled: platformReachable,
  })

  const gatewaysQuery = useQuery({
    queryKey: ['device-gateway', 'list'],
    queryFn: listDeviceGateways,
    enabled: platformReachable,
  })

  const realCountQuery = useQuery({
    queryKey: ['device-list', 'source-count', 'real'],
    queryFn: () => listDevices({ page: 1, pageSize: 100, sourceScope: 'real' }),
    enabled: platformReachable,
  })

  const sampleCountQuery = useQuery({
    queryKey: ['device-list', 'source-count', 'sample'],
    queryFn: () => listDevices({ page: 1, pageSize: 1, sourceScope: 'sample' }),
    enabled: platformReachable,
  })

  const deviceDetailQuery = useQuery({
    queryKey: ['device-detail', detailDeviceId],
    queryFn: () => getDevice(detailDeviceId ?? 0),
    enabled: platformReachable && Boolean(detailDeviceId),
  })

  const modelsUnavailable = !platformReachable || modelsQuery.isError
  const gatewaysUnavailable = !platformReachable || gatewaysQuery.isError
  const realCountUnavailable = !platformReachable || realCountQuery.isError || !realCountQuery.data
  const sampleCountUnavailable = !platformReachable || sampleCountQuery.isError || !sampleCountQuery.data
  const deviceWriteActionsDisabled = !canManageDevices || !platformReachable

  const modelOptions = useMemo(
    () =>
      (modelsUnavailable ? [] : modelsQuery.data?.items ?? []).map((item) => ({
        label: `${item.name}（${item.model_code}）`,
        value: item.model_code,
      })),
    [modelsQuery.data?.items, modelsUnavailable],
  )

  const selectedDeviceBase = devicesUnavailable || deviceDetailQuery.isError
    ? null
    : deviceDetailQuery.data
    ?? items.find((item) => item.id === detailDeviceId)
    ?? null
  const selectedDevice = useMemo(
    () => selectedDeviceBase
      ? mergeDevicesWithRealtime([selectedDeviceBase], realtimeState)[0]
      : null,
    [realtimeState, selectedDeviceBase],
  )
  const selectedGateway = gatewaysUnavailable
    ? undefined
    : gatewaysQuery.data?.find((item) => item.gateway_code === gatewayCode)
  const gatewayNameMap = useMemo(
    () => Object.fromEntries((gatewaysUnavailable ? [] : gatewaysQuery.data ?? []).map((item) => [item.gateway_code, item.name])),
    [gatewaysQuery.data, gatewaysUnavailable],
  )
  const realHardwareCount = realCountUnavailable
    ? '-'
    : (realCountQuery.data?.items ?? EMPTY_DEVICES).filter(deviceSupportsControl).length
  const realReadOnlyCount = realCountUnavailable
    ? '-'
    : (realCountQuery.data?.items ?? EMPTY_DEVICES).filter((item) => !deviceSupportsControl(item)).length

  const handleSourceScopeChange = (nextScope: DeviceSourceScope) => {
    const nextParams = new URLSearchParams(searchParams)
    nextParams.set('source', nextScope)
    nextParams.delete('gatewayCode')
    setSearchParams(nextParams, { replace: true })
    setPagination((current) => ({ ...current, current: 1 }))
    setDetailDeviceId(null)
  }

  const createMutation = useMutation({
    mutationFn: (payload: DevicePayload) => createDevice(payload),
    onSuccess: () => {
      message.success('创建设备成功')
      void queryClient.invalidateQueries({ queryKey: ['device-list'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '创建设备失败'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ deviceId, payload }: { deviceId: number; payload: DevicePayload }) => updateDevice(deviceId, payload),
    onSuccess: () => {
      message.success('保存设备成功')
      setEditingDevice(null)
      void queryClient.invalidateQueries({ queryKey: ['device-list'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '保存设备失败'))
    },
  })

  const controlMutation = useMutation({
    mutationFn: ({ deviceId, command }: { deviceId: number; command: DeviceControlCommand }) =>
      controlDevice(deviceId, { command }),
    onSuccess: (result) => {
      message.success(result.result_message || '设备远程控制成功')
      void queryClient.invalidateQueries({ queryKey: ['device-list'] })
      void queryClient.invalidateQueries({ queryKey: ['device-detail', result.device.id] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '设备远程控制失败'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (deviceId: number) => deleteDevice(deviceId),
    onSuccess: () => {
      message.success('删除设备成功')
      setDetailDeviceId(null)
      void queryClient.invalidateQueries({ queryKey: ['device-list'] })
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, '删除设备失败'))
    },
  })

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '当前视图记录', value: devicesUnavailable || !devicesQuery.data ? '-' : devicesQuery.data.total, suffix: '条' }} />
        <StatisticCard statistic={{ title: '真实可控硬件', value: realHardwareCount, suffix: '台' }} />
		<StatisticCard statistic={{ title: '只读实体', value: realReadOnlyCount, suffix: '条' }} />
        <StatisticCard statistic={{ title: '平台样例记录', value: sampleCountUnavailable ? '-' : sampleCountQuery.data.total, suffix: '条' }} />
      </div>

      <Segmented<DeviceSourceScope>
        block
        value={sourceScope}
        onChange={handleSourceScopeChange}
        options={[
          { label: `HA 接入实体（${realCountUnavailable ? '-' : realCountQuery.data.total}）`, value: 'real' },
          { label: `平台样例（${sampleCountUnavailable ? '-' : sampleCountQuery.data.total}）`, value: 'sample' },
          { label: '全部设备', value: 'all' },
        ]}
      />

      {selectedGateway ? (
        <Space size={8}>
          <Typography.Text type="secondary">已限定网关</Typography.Text>
          <Tag>{selectedGateway.name}</Tag>
        </Space>
      ) : null}

      {devicesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="设备清单加载失败"
          description={getRequestErrorDescription(devicesQuery.error, '当前无法获取设备清单，请稍后重试。')}
          action={<Button size="small" onClick={() => void devicesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {!devicesQuery.isLoading
        && !devicesQuery.isError
        && devicesQuery.data?.access_restricted
        && (devicesQuery.data.total ?? 0) === 0
        && !filters.keyword
        && !filters.category
        && !filters.status ? (
          <Alert
            showIcon
            type="info"
            message={sourceScope === 'real' ? '当前账号暂无可见的真实接入设备' : '当前账号暂无可见设备'}
            description="设备列表受设备访问策略控制，可由管理员在设备访问权限控制中调整授权范围。"
          />
        ) : null}

      <StandardFilterCard
        title="设备筛选"
        onFinish={async (values) => {
          setFilters({
            keyword: values.keyword ?? '',
            category: values.category ?? '',
            status: values.status ?? '',
          })
          setPagination((current) => ({ ...current, current: 1 }))
          return true
        }}
      >
          <ProFormText name="keyword" label="关键字" placeholder="设备名称 / Product Key / 分组" />
          <ProFormText name="category" label="设备分类" placeholder="例如：lighting / sensor" />
          <ProFormSelect
            name="status"
            label="最近状态"
            options={[
              { label: '在线', value: 'online' },
              { label: '离线', value: 'offline' },
              { label: '停用', value: 'disabled' },
            ]}
          />
      </StandardFilterCard>

      <ProTable<DeviceWithRealtime>
        rowKey="id"
        search={false}
        options={false}
        loading={devicesQuery.isLoading}
        headerTitle={sourceScope === 'real' ? '真实接入设备' : sourceScope === 'sample' ? '平台样例设备' : '全部设备'}
        dataSource={devicesUnavailable ? [] : displayedItems}
        locale={{
          emptyText: (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={devicesUnavailable
                ? '平台服务暂不可达，正在等待自动恢复'
                : devicesQuery.data?.access_restricted
                  ? '当前账号暂无可见设备'
                  : '暂无设备数据'}
            />
          ),
        }}
        toolBarRender={() => sourceScope === 'real' ? [] : [
          <DrawerForm<DevicePayload>
            key="create-device"
            title="设备注册"
            trigger={
              <Button type="primary" disabled={deviceWriteActionsDisabled}>
                注册平台设备
              </Button>
            }
            width={460}
            onFinish={async (values) => {
              if (!platformReachable) {
                message.warning('平台服务暂不可达，当前无法注册设备')
                return false
              }
              await createMutation.mutateAsync(values)
              return true
            }}
          >
            <ProFormText name="name" label="设备名称" rules={[{ required: true, message: '请输入设备名称' }]} />
            <ProFormText name="product_key" label="Product Key" rules={[{ required: true, message: '请输入 Product Key' }]} />
            <ProFormText name="category" label="设备分类" rules={[{ required: true, message: '请输入设备分类' }]} />
            <ProFormSelect name="model_code" label="设备模型" options={modelOptions} placeholder="请选择设备模型" />
            <ProFormText name="group_name" label="所属分组" />
            <ProFormText name="tags" label="设备标签" />
            <ProFormSelect
              name="status"
              label="设备状态"
              initialValue="offline"
              options={[
                { label: '在线', value: 'online' },
                { label: '离线', value: 'offline' },
                { label: '停用', value: 'disabled' },
              ]}
            />
            <ProFormTextArea name="description" label="设备说明" />
          </DrawerForm>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: devicesUnavailable ? 0 : devicesQuery.data?.total ?? 0,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        columns={[
          {
            title: '设备名称',
            dataIndex: 'name',
            render: (_, record) => (
              <Space direction="vertical" size={0}>
                <Typography.Text strong>{record.name}</Typography.Text>
                <Typography.Text type="secondary">{record.product_key}</Typography.Text>
              </Space>
            ),
          },
          {
            title: '接入性质',
            key: 'source_kind',
            width: 140,
            render: (_, record) => renderDeviceSource(record),
          },
          {
            title: '接入来源',
            key: 'source',
            width: 260,
            render: (_, record) => (
              <Space direction="vertical" size={0}>
                <Typography.Text>{gatewayNameMap[record.gateway_code] || record.gateway_code || '手工注册'}</Typography.Text>
                <Typography.Text type="secondary" copyable={Boolean(record.external_device_id)}>
                  {record.external_device_id || record.source_type || '-'}
                </Typography.Text>
              </Space>
            ),
          },
          {
            title: '分类',
            dataIndex: 'category',
            render: (_, record) => <Tag color="blue">{record.category}</Tag>,
          },
          {
            title: '设备模型',
            dataIndex: 'model_code',
            width: 180,
            render: (value) => value || '-',
          },
          {
            title: '分组',
            dataIndex: 'group_name',
            render: (value) => value || '-',
          },
          {
            title: '标签',
            dataIndex: 'tags',
            render: (value) => value || '-',
          },
          {
            title: '最近状态',
            dataIndex: 'status',
            render: (_, record) => renderStatus(record),
          },
          {
            title: '说明',
            dataIndex: 'description',
            ellipsis: true,
            render: (value) => value || '-',
          },
          {
            title: '更新时间',
            dataIndex: 'updated_at',
            width: 180,
            render: (_, record) => formatDateTime(record.updated_at),
          },
          {
            title: '操作',
            key: 'option',
            width: 240,
            fixed: 'right',
            render: (_, record) => (
              <Space size={4}>
                <Button type="link" onClick={() => setDetailDeviceId(record.id)}>
                  详情
                </Button>
                {!isRealDevice(record) ? (
                  <Button type="link" disabled={deviceWriteActionsDisabled} onClick={() => setEditingDevice(record)}>
                    编辑
                  </Button>
                ) : null}
              </Space>
            ),
          },
        ]}
        scroll={{ x: 'max-content', scrollToFirstRowOnChange: true }}
      />

      <DrawerForm<DevicePayload>
        title="编辑设备"
        open={Boolean(editingDevice)}
        width={460}
        drawerProps={{
          destroyOnHidden: true,
          onClose: () => setEditingDevice(null),
        }}
        initialValues={editingDevice ?? undefined}
        onFinish={async (values) => {
          if (!editingDevice || !platformReachable) {
            if (!platformReachable) {
              message.warning('平台服务暂不可达，当前无法保存设备')
            }
            return false
          }
          await updateMutation.mutateAsync({
            deviceId: editingDevice.id,
            payload: values,
          })
          return true
        }}
      >
        <ProFormText name="name" label="设备名称" rules={[{ required: true, message: '请输入设备名称' }]} />
        <ProFormText name="product_key" label="Product Key" rules={[{ required: true, message: '请输入 Product Key' }]} />
        <ProFormText name="category" label="设备分类" rules={[{ required: true, message: '请输入设备分类' }]} />
        <ProFormSelect name="model_code" label="设备模型" options={modelOptions} placeholder="请选择设备模型" />
        <ProFormText name="group_name" label="所属分组" />
        <ProFormText name="tags" label="设备标签" />
        <ProFormSelect
          name="status"
          label="设备状态"
          options={[
            { label: '在线', value: 'online' },
            { label: '离线', value: 'offline' },
            { label: '停用', value: 'disabled' },
          ]}
        />
        <ProFormTextArea name="description" label="设备说明" />
      </DrawerForm>

      <Drawer
        title="设备详情"
        open={Boolean(detailDeviceId)}
        width={640}
        destroyOnHidden
        onClose={() => setDetailDeviceId(null)}
        extra={
          selectedDevice ? (
            <Space>
              {deviceSupportsControl(selectedDevice) ? (
                basicControlActions.map((item) => {
                  const disabledReason = getControlDisabledReason(selectedDevice, canManageDevices, platformReachable)
                  return (
                    <Tooltip key={item.command} title={disabledReason || undefined}>
                      <span>
                        <Button
                          danger={item.danger}
                          disabled={Boolean(disabledReason)}
                          loading={controlMutation.isPending}
                          onClick={() => controlMutation.mutate({ deviceId: selectedDevice.id, command: item.command })}
                        >
                          {item.label}
                        </Button>
                      </span>
                    </Tooltip>
                  )
                })
              ) : (
                <Tag color="default">{isRealDevice(selectedDevice) ? '只读实体' : '未接执行器'}</Tag>
              )}
              {!isRealDevice(selectedDevice) ? (
                <Popconfirm
                  title="确定删除该设备吗？"
                  onConfirm={() => deleteMutation.mutate(selectedDevice.id)}
                  disabled={deviceWriteActionsDisabled}
                >
                  <Button danger disabled={deviceWriteActionsDisabled} loading={deleteMutation.isPending}>
                    删除
                  </Button>
                </Popconfirm>
              ) : null}
            </Space>
          ) : null
        }
      >
        {devicesUnavailable ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="平台服务暂不可达，设备详情已隐藏" />
        ) : deviceDetailQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="设备详情加载失败"
            description={getRequestErrorDescription(deviceDetailQuery.error, '当前无法获取设备详情，请稍后重试。')}
            action={<Button size="small" onClick={() => void deviceDetailQuery.refetch()}>重新加载</Button>}
          />
        ) : selectedDevice ? (
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <ProDescriptions<DeviceWithRealtime>
              column={2}
              dataSource={selectedDevice}
              loading={deviceDetailQuery.isLoading}
              columns={[
                { title: '设备名称', dataIndex: 'name' },
                { title: 'Product Key', dataIndex: 'product_key', copyable: true },
                { title: '设备分类', dataIndex: 'category' },
                { title: '设备模型', dataIndex: 'model_code', render: (_, record) => record.model_code || '-' },
                { title: '所属分组', dataIndex: 'group_name', render: (_, record) => record.group_name || '-' },
                { title: '设备标签', dataIndex: 'tags', render: (_, record) => record.tags || '-' },
                { title: '设备状态', dataIndex: 'status', render: (_, record) => renderStatus(record) },
                { title: '接入性质', key: 'source_kind', render: (_, record) => renderDeviceSource(record) },
                { title: '接入网关', dataIndex: 'gateway_code', render: (_, record) => gatewayNameMap[record.gateway_code] || record.gateway_code || '-' },
                { title: '通信协议', dataIndex: 'protocol_type', render: (_, record) => record.protocol_type || '-' },
                { title: '外部设备ID', dataIndex: 'external_device_id', copyable: true, render: (_, record) => record.external_device_id || '-' },
                { title: '数据来源', dataIndex: 'source_type', render: (_, record) => record.source_type || '-' },
                {
                  title: isLiveDeviceStatus(selectedDevice.status_source) ? '实时回读时间' : '最近同步',
                  dataIndex: 'last_sync_at',
                  span: 2,
                  render: (_, record) => formatDateTime(record.reported_at || record.last_sync_at),
                },
                { title: '设备说明', dataIndex: 'description', span: 2, render: (_, record) => record.description || '-' },
              ]}
            />
          </Space>
        ) : null}
      </Drawer>
    </Space>
  )
}
