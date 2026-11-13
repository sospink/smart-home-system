import { DownOutlined, UpOutlined } from '@ant-design/icons'
import { ProCard, QueryFilter } from '@ant-design/pro-components'
import { Button, Form, Space } from 'antd'
import type { ReactNode } from 'react'
import { useState } from 'react'

interface StandardFilterCardProps<T extends object = Record<string, never>> {
  title: ReactNode
  children: ReactNode
  initialValues?: Partial<T>
  defaultCollapsed?: boolean
  showActions?: boolean
  showCollapse?: boolean
  extra?: ReactNode
  colSpan?: string | number
  onFinish?: (values: T) => boolean | void | Promise<boolean | void>
  onReset?: (values: T) => boolean | void | Promise<boolean | void>
}

// 统一筛选卡片：按钮固定在标题栏右侧，字段区仅负责承载 QueryFilter 表单项。
export function StandardFilterCard<T extends object = Record<string, never>>({
  title,
  children,
  initialValues,
  defaultCollapsed = false,
  showActions = true,
  showCollapse = true,
  extra,
  colSpan,
  onFinish,
  onReset,
}: StandardFilterCardProps<T>) {
  const [form] = Form.useForm<T>()
  const [collapsed, setCollapsed] = useState(defaultCollapsed)

  const handleReset = async () => {
    form.resetFields()
    const values = form.getFieldsValue() as T

    if (onReset) {
      await onReset(values)
      return
    }

    await onFinish?.(values)
  }

  const handleFinish = async (values: T) => {
    await onFinish?.(values)
  }

  const actionExtra = showActions ? (
    <Space size={8} className="standard-filter-card__actions">
      <Button autoInsertSpace={false} onClick={handleReset}>重置</Button>
      <Button autoInsertSpace={false} type="primary" onClick={() => form.submit()}>
        查询
      </Button>
      {showCollapse ? (
        <Button
          type="link"
          className="standard-filter-card__collapse"
          icon={collapsed ? <DownOutlined /> : <UpOutlined />}
          onClick={() => setCollapsed((current) => !current)}
        >
          {collapsed ? '展开' : '收起'}
        </Button>
      ) : null}
    </Space>
  ) : null

  return (
    <ProCard
      title={title}
      colSpan={colSpan}
      className="standard-filter-card"
      extra={
        <Space size={12} className="standard-filter-card__extra">
          {extra}
          {actionExtra}
        </Space>
      }
    >
      <QueryFilter<T>
        form={form}
        initialValues={initialValues}
        collapsed={collapsed}
        submitter={false}
        defaultCollapsed={defaultCollapsed}
        onFinish={handleFinish}
      >
        {children}
      </QueryFilter>
    </ProCard>
  )
}
