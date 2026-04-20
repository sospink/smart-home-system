import { DrawerForm, ProCard, ProFormSelect, ProFormText, ProFormTextArea, ProTable, QueryFilter, StatisticCard } from '@ant-design/pro-components'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Alert, Button, Space, Tag, Typography, message } from 'antd'
import { useMemo, useState } from 'react'

import { hasPermission } from '../../lib/permissions'
import { getRequestErrorDescription } from '../../lib/request'
import { createDevice, listDevices, updateDevice } from '../../services/devices'
import { useAuthStore } from '../../stores/auth-store'
import type { DeviceItem, DevicePayload } from '../../types/api'

interface DeviceFilters {
  keyword: string
  category: string
  status: string
}

interface DevicePagination {
  current: number
  pageSize: number
}

const initialFilters: DeviceFilters = {
  keyword: '',
  category: '',
  status: '',
}

function renderStatus(status: DeviceItem['status']) {
  if (status === 'online') {
    return <Tag color="success">在线</Tag>
  }

  if (status === 'disabled') {
    return <Tag color="default">停用</Tag>
  }

  return <Tag color="warning">离线</Tag>
}

export function DeviceListPage() {
  const queryClient = useQueryClient()
  const user = useAuthStore((state) => state.user)
  const canManageDevices = hasPermission(user, 'device.manage')
  const [filters, setFilters] = useState<DeviceFilters>(initialFilters)
  const [pagination, setPagination] = useState<DevicePagination>({
    current: 1,
    pageSize: 10,
  })

  const devicesQuery = useQuery({
    queryKey: ['device-list', filters, pagination],
    queryFn: () =>
      listDevices({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        category: filters.category,
        status: filters.status,
      }),
  })

  const items = devicesQuery.data?.items ?? []
  const [editingDevice, setEditingDevice] = useState<DeviceItem | null>(null)
  const onlineCount = useMemo(
    () => items.filter((item) => item.status === 'online').length,
    [items],
  )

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

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '设备总数', value: devicesQuery.data?.total ?? 0, suffix: '台' }} />
        <StatisticCard statistic={{ title: '当前在线', value: onlineCount, suffix: '台' }} />
        <StatisticCard statistic={{ title: '设备分组', value: new Set(items.map((item) => item.group_name)).size, suffix: '组' }} />
        <StatisticCard statistic={{ title: '管理能力', value: '设备台账', description: '恢复为可编译的设备清单页' }} />
      </div>

      {devicesQuery.isError ? (
        <Alert showIcon type="error" message="设备清单加载失败" description="请检查接口服务或稍后重试。" />
      ) : null}

      <ProCard title="设备筛选">
        <QueryFilter
          defaultCollapsed={false}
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
            label="状态"
            options={[
              { label: '在线', value: 'online' },
              { label: '离线', value: 'offline' },
              { label: '停用', value: 'disabled' },
            ]}
          />
        </QueryFilter>
      </ProCard>

      <ProTable<DeviceItem>
        rowKey="id"
        search={false}
        options={false}
        loading={devicesQuery.isLoading}
        headerTitle="设备列表"
        dataSource={items}
        toolBarRender={() => [
          <DrawerForm<DevicePayload>
            key="create-device"
            title="新建设备"
            trigger={
              <Button type="primary" disabled={!canManageDevices}>
                新建设备
              </Button>
            }
            width={460}
            onFinish={async (values) => {
              await createMutation.mutateAsync(values)
              return true
            }}
          >
            <ProFormText name="name" label="设备名称" rules={[{ required: true, message: '请输入设备名称' }]} />
            <ProFormText name="product_key" label="Product Key" rules={[{ required: true, message: '请输入 Product Key' }]} />
            <ProFormText name="category" label="设备分类" rules={[{ required: true, message: '请输入设备分类' }]} />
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
          total: devicesQuery.data?.total ?? 0,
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
            title: '分类',
            dataIndex: 'category',
            render: (_, record) => <Tag color="blue">{record.category}</Tag>,
          },
          {
            title: '租户',
            dataIndex: 'tenant_code',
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
            title: '状态',
            dataIndex: 'status',
            render: (_, record) => renderStatus(record.status),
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
          },
          {
            title: '操作',
            key: 'option',
            width: 120,
            fixed: 'right',
            render: (_, record) => (
              <Button type="link" disabled={!canManageDevices} onClick={() => setEditingDevice(record)}>
                编辑
              </Button>
            ),
          },
        ]}
      />

      <DrawerForm<DevicePayload>
        title="编辑设备"
        open={Boolean(editingDevice)}
        width={460}
        drawerProps={{
          destroyOnClose: true,
          onClose: () => setEditingDevice(null),
        }}
        initialValues={editingDevice ?? undefined}
        onFinish={async (values) => {
          if (!editingDevice) {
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
    </Space>
  )
}
