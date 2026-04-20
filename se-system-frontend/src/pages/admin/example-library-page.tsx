import {
  CodeOutlined,
  CopyOutlined,
  LaptopOutlined,
  LinkOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Alert, App, Button, Empty, Input, List, Segmented, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import { CodePreview } from '../../components/common/code-preview'

type ExampleLanguage = 'JavaScript' | 'Python'

interface ExampleItem {
  key: string
  title: string
  category: string
  description: string
  scenarios: string[]
  code: Record<ExampleLanguage, string>
}

function buildExampleCode(example: ExampleItem, language: ExampleLanguage) {
  const coreSnippet = example.code[language]

  if (language === 'JavaScript') {
    return `import axios from 'axios'

const accessToken = '请替换为你的 access token'
const request = axios.create({
  baseURL: '/api/v1',
  headers: {
    Authorization: \`Bearer \${accessToken}\`,
  },
})

async function runExample() {
  // 场景：${example.title}
  // 覆盖：${example.scenarios.join(' / ')}
  ${coreSnippet}
}

runExample().catch((error) => {
  console.error('示例执行失败', error)
})`
  }

  return `import requests

ACCESS_TOKEN=*** access token'
headers = {
    'Authorization': f'Bearer {ACCESS_TOKEN}',
}

# 场景：${example.title}
# 覆盖：${example.scenarios.join(' / ')}
${coreSnippet}
`
}

const exampleItems: ExampleItem[] = [
  {
    key: 'device-control',
    title: '设备控制',
    category: '设备接入',
    description: '调用设备控制接口，切换灯光开关状态。',
    scenarios: ['智能照明控制'],
    code: {
      JavaScript:
        "const res = await fetch('/api/v1/devices/1/control', { method: 'POST', body: JSON.stringify({ action: 'toggle' }) })",
      Python:
        "response = requests.post('/api/v1/devices/1/control', json={'action': 'toggle'})",
    },
  },
  {
    key: 'device-status',
    title: '状态订阅',
    category: '设备接入',
    description: '订阅设备状态变化并刷新 UI。',
    scenarios: ['环境监测看板', '安防监控面板'],
    code: {
      JavaScript:
        "socket.onmessage = (event) => { const payload = JSON.parse(event.data); updateDeviceStatus(payload) }",
      Python:
        'for message in websocket: handle_device_status(json.loads(message))',
    },
  },
  {
    key: 'data-query',
    title: '数据查询',
    category: '数据服务',
    description: '查询某个设备最近 24 小时的运行数据。',
    scenarios: ['环境监测看板', '能源管理统计'],
    code: {
      JavaScript:
        "const data = await request.get('/api/v1/data/query', { params: { device_id: 1, range: '24h' } })",
      Python:
        "data = requests.get('/api/v1/data/query', params={'device_id': 1, 'range': '24h'}).json()",
    },
  },
  {
    key: 'scene-trigger',
    title: '场景联动',
    category: '场景引擎',
    description: '根据温度阈值触发空调联动。',
    scenarios: ['场景联动配置'],
    code: {
      JavaScript:
        "if (temperature > 28) { await request.post('/api/v1/scenes/auto-cooling/execute') }",
      Python:
        "if temperature > 28: requests.post('/api/v1/scenes/auto-cooling/execute')",
    },
  },
  {
    key: 'api-debug',
    title: '接口调试',
    category: '开发工具',
    description: '在平台内构造请求并查看 JSON 响应。',
    scenarios: ['开发调试'],
    code: {
      JavaScript:
        "const result = await request.request({ url: '/users', method: 'GET' }); console.log(result.data)",
      Python:
        "result = requests.get('/api/v1/users', headers=headers); print(result.json())",
    },
  },
  {
    key: 'tenant-scope',
    title: '租户隔离',
    category: '权限安全',
    description: '在请求头里传入工作空间上下文，验证多租户隔离。',
    scenarios: ['权限安全'],
    code: {
      JavaScript:
        "await request.get('/api/v1/workspaces/current/devices', { headers: { 'X-Workspace-ID': 'alpha' } })",
      Python:
        "requests.get('/api/v1/workspaces/current/devices', headers={'X-Workspace-ID': 'alpha'})",
    },
  },
  {
    key: 'template-import',
    title: '模板导入',
    category: '应用模板',
    description: '一键导入模板到低代码工作台。',
    scenarios: ['模板导入', '场景联动配置'],
    code: {
      JavaScript:
        "await request.post('/api/v1/templates/scene-lighting/import', { project_name: '照明中控演示' })",
      Python:
        "requests.post('/api/v1/templates/scene-lighting/import', json={'project_name': '照明中控演示'})",
    },
  },
  {
    key: 'audit-log',
    title: '审计追踪',
    category: '权限安全',
    description: '查询用户关键操作的审计日志。',
    scenarios: ['安防监控面板', '权限安全'],
    code: {
      JavaScript:
        "const logs = await request.get('/api/v1/audit/logs', { params: { operator: 'admin' } })",
      Python:
        "logs = requests.get('/api/v1/audit/logs', params={'operator': 'admin'}).json()",
    },
  },
]

export function ExampleLibraryPage() {
  const { message } = App.useApp()
  const [keyword, setKeyword] = useState('')
  const [language, setLanguage] = useState<ExampleLanguage>('JavaScript')
  const [selectedKey, setSelectedKey] = useState(exampleItems[0].key)

  const filteredExamples = useMemo(
    () =>
      exampleItems.filter((item) => {
        const value = keyword.trim().toLowerCase()
        return (
          !value ||
          item.title.toLowerCase().includes(value) ||
          item.category.toLowerCase().includes(value) ||
          item.description.toLowerCase().includes(value)
        )
      }),
    [keyword],
  )

  const selectedExample =
    filteredExamples.find((item) => item.key === selectedKey) ??
    filteredExamples[0] ??
    null

  const handleCopy = async () => {
    if (!selectedExample) {
      message.warning('当前没有可复制的示例代码')
      return
    }

    await navigator.clipboard.writeText(buildExampleCode(selectedExample, language))
    message.success('代码已复制到剪贴板')
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '场景示例', value: exampleItems.length, suffix: '个' }} />
        <StatisticCard statistic={{ title: '当前语言', value: language, description: '支持语言切换与复制' }} />
        <StatisticCard statistic={{ title: '覆盖场景', value: '典型场景', description: '照明 / 环境 / 能源 / 安防 / 场景联动' }} />
        <StatisticCard statistic={{ title: '页面能力', value: '完整示例', description: '示例列表 + 代码区' }} />
      </div>

      <ProCard title="场景筛选快捷入口" extra={<Tag color="processing">代码示例库</Tag>}>
        <Space size={[8, 8]} wrap>
          {['智能照明控制', '环境监测看板', '能源管理统计', '安防监控面板', '场景联动配置'].map((scenario) => (
            <Button key={scenario} onClick={() => setKeyword(scenario)}>
              {scenario}
            </Button>
          ))}
          <Button onClick={() => setKeyword('')}>查看全部示例</Button>
        </Space>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="28%" title="示例列表区" extra={<Tag color="processing">左侧列表</Tag>}>
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            {!filteredExamples.length ? (
              <Alert
                showIcon
                type="warning"
                message="当前筛选条件下没有匹配示例"
                description="请清空关键字，恢复 8 个典型场景示例后再继续查看。"
              />
            ) : null}
            <Input
              allowClear
              size="large"
              placeholder="搜索场景、分类或关键词"
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
            />
            <List
              rowKey="key"
              dataSource={filteredExamples}
              renderItem={(item) => (
                <List.Item
                  className={`example-item ${item.key === selectedExample?.key ? 'example-item--active' : ''}`}
                  onClick={() => setSelectedKey(item.key)}
                >
                  <List.Item.Meta
                    avatar={<CodeOutlined style={{ color: '#1677ff' }} />}
                    title={item.title}
                    description={
                      <Space direction="vertical" size={6}>
                        <Tag bordered={false} color="blue">
                          {item.category}
                        </Tag>
                        <Typography.Text type="secondary">{item.description}</Typography.Text>
                      </Space>
                    }
                  />
                </List.Item>
              )}
            />
          </Space>
        </ProCard>

        <ProCard
          colSpan="72%"
          title="代码预览区"
          extra={
            <Space size={12}>
              <Segmented<ExampleLanguage>
                options={['JavaScript', 'Python']}
                value={language}
                onChange={(value) => setLanguage(value)}
              />
              <Button
                icon={<CopyOutlined />}
                onClick={() => void handleCopy()}
                disabled={!selectedExample}
              >
                复制代码
              </Button>
            </Space>
          }
        >
          {selectedExample ? (
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <div className="example-header">
                <Space size={10}>
                  <Typography.Title level={4} style={{ margin: 0 }}>
                    {selectedExample.title}
                  </Typography.Title>
                  <Tag color="blue">{selectedExample.category}</Tag>
                  {selectedExample.scenarios.map((scenario) => (
                    <Tag key={scenario} color="processing">
                      {scenario}
                    </Tag>
                  ))}
                </Space>
                <Typography.Paragraph type="secondary" style={{ margin: 0 }}>
                  {selectedExample.description}
                </Typography.Paragraph>
              </div>

              <div className="example-meta">
                <Tag icon={<LaptopOutlined />} color="processing">
                  代码预览
                </Tag>
                <Tag icon={<LinkOutlined />}>支持直接复制</Tag>
                <Tag icon={<ThunderboltOutlined />}>适合现场演示</Tag>
              </div>

              <CodePreview
                title="完整代码示例"
                code={buildExampleCode(selectedExample, language)}
                language={language === 'JavaScript' ? 'javascript' : 'plaintext'}
                minHeight={320}
                maxHeight={720}
              />
            </Space>
          ) : (
            <Empty description="当前没有可预览的示例代码，请先清空搜索条件。" />
          )}
        </ProCard>
      </ProCard>
    </Space>
  )
}
