import { AppstoreAddOutlined, CheckCircleOutlined, EyeOutlined, FolderOpenOutlined } from '@ant-design/icons'
import { ProCard, ProFormSelect, ProFormText, StatisticCard } from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, Button, Empty, List, Space, Tag, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'
import { useNavigate } from 'react-router-dom'

import { StandardFilterCard } from '../../components/common/standard-filter-card'
import { getPlatformConnectivitySnapshot, subscribePlatformConnectivity } from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { listTemplates } from '../../services/templates'

const contractScenes = ['智能照明', '环境监测', '能源管理', '安防监控', '场景联动']

export function TemplateLibraryPage() {
  const navigate = useNavigate()
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const [filters, setFilters] = useState({
    keyword: '',
    category: '',
  })

  const templatesQuery = useQuery({
    queryKey: ['template-library-all'],
    queryFn: () => listTemplates({}),
    enabled: platformReachable,
  })

  const templatesUnavailable = !platformReachable || templatesQuery.isError
  const templatesReady = !templatesUnavailable && Boolean(templatesQuery.data)
  const allItems = useMemo(
    () => (templatesUnavailable ? [] : templatesQuery.data?.items ?? []),
    [templatesQuery.data?.items, templatesUnavailable],
  )
  const items = useMemo(() => {
    const normalizedKeyword = filters.keyword.trim().toLowerCase()
    return allItems.filter((item) => {
      const matchesCategory = !filters.category || item.category === filters.category
      const matchesKeyword = !normalizedKeyword || [
        item.name,
        item.summary,
        item.category,
        item.tags.join(' '),
        item.scenes.join(' '),
      ].join(' ').toLowerCase().includes(normalizedKeyword)
      return matchesCategory && matchesKeyword
    })
  }, [allItems, filters.category, filters.keyword])
  const categoryOptions = useMemo(
    () => Array.from(new Set(allItems.map((item) => item.category))).map((item) => ({ label: item, value: item })),
    [allItems],
  )
  const sceneMappings = useMemo(
    () =>
      contractScenes.map((scene) => ({
        scene,
        templates: allItems.filter((item) => item.scenes.includes(scene)),
      })),
    [allItems],
  )

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '模板总数', value: templatesReady ? templatesQuery.data?.total ?? 0 : '-', suffix: '套' }} />
        <StatisticCard statistic={{ title: '合同场景覆盖', value: templatesReady ? sceneMappings.filter((item) => item.templates.length > 0).length : '-', suffix: '类' }} />
        <StatisticCard statistic={{ title: '适配终端', value: 'Web / H5' }} />
        <StatisticCard statistic={{ title: '下游链路', value: '导入 / 编辑 / 发布' }} />
      </div>

      {templatesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="模板库加载失败"
          description={getRequestErrorDescription(templatesQuery.error, '当前无法读取应用模板，请稍后重试。')}
          action={<Button onClick={() => void templatesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProCard title="模板场景覆盖映射" loading={templatesQuery.isLoading && !templatesUnavailable}>
        {templatesUnavailable ? (
          <Empty description="平台服务暂不可达，正在等待自动恢复" />
        ) : (
          <List
            grid={{ gutter: 12, column: 5 }}
            dataSource={sceneMappings}
            renderItem={(item) => (
              <List.Item>
                <ProCard size="small" bordered={false}>
                  <Space direction="vertical" size={8} style={{ width: '100%' }}>
                    <Space>
                      <CheckCircleOutlined style={{ color: item.templates.length > 0 ? '#52c41a' : '#bfbfbf' }} />
                      <Typography.Text strong>{item.scene}</Typography.Text>
                    </Space>
                    <Typography.Text type="secondary" ellipsis={{ tooltip: item.templates.map((template) => template.name).join(' / ') }}>
                      {item.templates.length > 0 ? item.templates.map((template) => template.name).join(' / ') : '暂无模板'}
                    </Typography.Text>
                  </Space>
                </ProCard>
              </List.Item>
            )}
          />
        )}
      </ProCard>

      <StandardFilterCard title="模板筛选" showActions={false}>
        <ProFormText
          name="keyword"
          label="关键字"
          placeholder="模板名称 / 场景 / 标签"
          fieldProps={{
            value: filters.keyword,
            onChange: (event) => setFilters((current) => ({ ...current, keyword: event.target.value })),
          }}
        />
        <ProFormSelect
          name="category"
          label="分类"
          options={categoryOptions}
          fieldProps={{
            allowClear: true,
            value: filters.category || undefined,
            onChange: (value) => setFilters((current) => ({ ...current, category: value ?? '' })),
          }}
        />
      </StandardFilterCard>

      <ProCard title="模板列表" loading={templatesQuery.isLoading && !templatesUnavailable}>
        {items.length === 0 ? (
          <Empty description={templatesUnavailable ? '平台服务暂不可达，正在等待自动恢复' : '当前没有命中的模板'} />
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
