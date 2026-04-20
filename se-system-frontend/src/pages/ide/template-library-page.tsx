import { AppstoreAddOutlined, EyeOutlined, FolderOpenOutlined } from '@ant-design/icons'
import { ProCard, ProFormSelect, ProFormText, QueryFilter, StatisticCard } from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, Button, Empty, List, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { listTemplates } from '../../services/templates'

export function TemplateLibraryPage() {
  const navigate = useNavigate()
  const [filters, setFilters] = useState({
    keyword: '',
    category: '',
  })

  const templatesQuery = useQuery({
    queryKey: ['template-library', filters],
    queryFn: () => listTemplates(filters),
  })

  const items = templatesQuery.data?.items ?? []
  const categoryOptions = useMemo(
    () => Array.from(new Set(items.map((item) => item.category))).map((item) => ({ label: item, value: item })),
    [items],
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '模板总数', value: templatesQuery.data?.total ?? 0, suffix: '套' }} />
        <StatisticCard statistic={{ title: '当前分类', value: filters.category || '全部' }} />
        <StatisticCard statistic={{ title: '适配终端', value: 'Web / H5' }} />
        <StatisticCard statistic={{ title: '下游能力', value: '导入 + 脚手架' }} />
      </div>

      {templatesQuery.isError ? (
        <Alert showIcon type="error" message="模板库加载失败" description="请稍后重试。" />
      ) : null}

      <ProCard title="模板筛选">
        <QueryFilter
          defaultCollapsed={false}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? '',
              category: values.category ?? '',
            })
            return true
          }}
        >
          <ProFormText name="keyword" label="关键字" placeholder="模板名称 / 场景 / 标签" />
          <ProFormSelect name="category" label="分类" options={categoryOptions} />
        </QueryFilter>
      </ProCard>

      <ProCard title="模板列表" loading={templatesQuery.isLoading}>
        {items.length === 0 ? (
          <Empty description="当前没有命中的模板" />
        ) : (
          <List
            grid={{ gutter: 16, column: 2 }}
            dataSource={items}
            renderItem={(item) => (
              <List.Item>
                <ProCard
                  title={item.name}
                  extra={<Tag color="processing">{item.category}</Tag>}
                  headerBordered
                  bodyStyle={{ minHeight: 240 }}
                >
                  <Space direction="vertical" size={12} style={{ width: '100%' }}>
                    <Typography.Text type="secondary">{item.summary}</Typography.Text>
                    <Space wrap>
                      {item.tags.map((tag) => (
                        <Tag key={tag}>{tag}</Tag>
                      ))}
                    </Space>
                    <Space wrap>
                      {item.target_types.map((targetType) => (
                        <Tag key={targetType} color="blue">
                          {targetType}
                        </Tag>
                      ))}
                    </Space>
                    <Typography.Text type="secondary">场景：{item.scenes.join(' / ')}</Typography.Text>
                    <Space wrap>
                      <Button
                        type="primary"
                        icon={<EyeOutlined />}
                        onClick={() => navigate(`/ide/templates/${item.code}`)}
                      >
                        查看详情
                      </Button>
                      <Button
                        icon={<AppstoreAddOutlined />}
                        onClick={() => navigate(`/ide/templates/import?template=${item.code}`)}
                      >
                        导入模板
                      </Button>
                      <Button icon={<FolderOpenOutlined />} onClick={() => navigate('/ide/scaffold')}>
                        生成脚手架
                      </Button>
                    </Space>
                  </Space>
                </ProCard>
              </List.Item>
            )}
          />
        )}
      </ProCard>
    </Space>
  )
}
