import {
  CodeOutlined,
  CopyOutlined,
} from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Alert, App, Button, Empty, Input, List, Segmented, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import { CodePreview } from '../../components/common/code-preview'
import { copyTextToClipboard } from '../../lib/clipboard'

type ExampleLanguage = 'JavaScript' | 'Python'

interface ExampleItem {
  key: string
  title: string
  category: string
  description: string
  scenarios: string[]
  operationType: '只读' | '实时连接' | '写操作'
  executionNote?: string
  code: Record<ExampleLanguage, string>
}

function buildExampleCode(example: ExampleItem, language: ExampleLanguage) {
  const coreSnippet = example.code[language]

  if (language === 'JavaScript') {
    return `import axios from 'axios'

const accessToken = '<access_token>'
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

  return `import os
import requests

BASE_URL = os.getenv('SMART_HOME_BASE_URL', 'http://localhost:8081/api/v1').rstrip('/')
ACCESS_TOKEN = os.environ['SMART_HOME_ACCESS_TOKEN']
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
    operationType: '写操作',
    executionNote: '运行后会向指定设备下发真实控制指令，请先核对设备 ID、当前工作空间和设备控制权限。',
    code: {
      JavaScript:
        `const deviceId = Number('<device_id>')
  if (!Number.isInteger(deviceId) || deviceId <= 0) throw new Error('请填写设备列表中的目标设备 ID')
  const response = await request.post(\`/devices/\${deviceId}/control\`, { command: 'turn_on' })
  console.log(response.data)`,
      Python:
        `device_id = int(os.environ['SMART_HOME_CONTROL_DEVICE_ID'])
response = requests.post(
    f'{BASE_URL}/devices/{device_id}/control',
    headers=headers,
    json={'command': 'turn_on'},
    timeout=15,
)
response.raise_for_status()
print(response.json())`,
    },
  },
  {
    key: 'device-status',
    title: '状态订阅',
    category: '设备接入',
    description: '订阅设备状态变化并刷新 UI。',
    scenarios: ['环境监测看板', '安防监控面板'],
    operationType: '实时连接',
    code: {
      JavaScript:
        `const websocketProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const websocketURL = \`\${websocketProtocol}//\${window.location.host}/api/v1/ws/device-status\`
  const socket = new WebSocket(\`\${websocketURL}?token=\${encodeURIComponent(accessToken)}\`)
  socket.onmessage = (event) => console.log('设备状态事件', JSON.parse(event.data))
  socket.onerror = () => console.error('设备状态通道连接失败')`,
      Python:
        `import json
import websocket

websocket_base_url = BASE_URL.replace('https://', 'wss://', 1).replace('http://', 'ws://', 1)
socket = websocket.create_connection(
    f"{websocket_base_url}/ws/device-status?token={ACCESS_TOKEN}",
    timeout=15,
)
print('设备状态事件', json.loads(socket.recv()))
socket.close()`,
    },
  },
  {
    key: 'data-query',
    title: '数据查询',
    category: '数据服务',
    description: '查询某个设备最近 24 小时的运行数据。',
    scenarios: ['环境监测看板', '能源管理统计'],
    operationType: '只读',
    code: {
      JavaScript:
        `const endAt = new Date()
  const startAt = new Date(endAt.getTime() - 24 * 60 * 60 * 1000)
  const response = await request.get('/data/query', {
    params: { page: 1, pageSize: 20, startAt: startAt.toISOString(), endAt: endAt.toISOString() },
  })
  console.log(response.data)`,
      Python:
        `from datetime import datetime, timedelta, timezone

end_at = datetime.now(timezone.utc)
start_at = end_at - timedelta(hours=24)
response = requests.get(
    f'{BASE_URL}/data/query',
    headers=headers,
    params={'page': 1, 'pageSize': 20, 'startAt': start_at.isoformat(), 'endAt': end_at.isoformat()},
    timeout=15,
)
response.raise_for_status()
print(response.json())`,
    },
  },
  {
    key: 'scene-trigger',
    title: '场景联动',
    category: '场景引擎',
    description: '根据温度阈值执行已配置的目标场景。',
    scenarios: ['场景联动配置'],
    operationType: '写操作',
    executionNote: '运行后会真实执行目标场景及其设备动作，请先核对场景 ID、动作清单和设备控制范围。',
    code: {
      JavaScript:
        `const sceneId = Number('<scene_id>')
  const temperature = Number('<temperature>')
  if (!Number.isInteger(sceneId) || sceneId <= 0) throw new Error('请填写场景管理中的目标场景 ID')
  if (!Number.isFinite(temperature)) throw new Error('请填写当前温度')
  if (temperature > 28) {
    const response = await request.post(\`/scenes/\${sceneId}/execute\`, {
      trigger_source: 'application-rule',
      executed_by: 'developer-client',
    })
    console.log(response.data)
  }`,
      Python:
        `scene_id = int(os.environ['SMART_HOME_SCENE_ID'])
temperature = float(os.environ['SMART_HOME_TEMPERATURE'])
if temperature > 28:
    response = requests.post(
        f'{BASE_URL}/scenes/{scene_id}/execute',
        headers=headers,
        json={'trigger_source': 'application-rule', 'executed_by': 'developer-client'},
        timeout=15,
    )
    response.raise_for_status()
    print(response.json())`,
    },
  },
  {
    key: 'api-debug',
    title: '接口调试',
    category: '开发工具',
    description: '在平台内构造请求并查看 JSON 响应。',
    scenarios: ['开发调试'],
    operationType: '只读',
    code: {
      JavaScript:
        "const response = await request.get('/roles', { params: { page: 1, pageSize: 10 } }); console.log(response.data)",
      Python:
        `response = requests.get(
    f'{BASE_URL}/roles',
    headers=headers,
    params={'page': 1, 'pageSize': 10},
    timeout=15,
)
response.raise_for_status()
print(response.json())`,
    },
  },
  {
    key: 'tenant-scope',
    title: '租户隔离',
    category: '权限安全',
    description: '读取当前会话工作空间，并查询该工作空间下的设备范围。',
    scenarios: ['权限安全'],
    operationType: '只读',
    code: {
      JavaScript:
        `const sessionResponse = await request.get('/auth/session')
  const devicesResponse = await request.get('/devices', { params: { page: 1, pageSize: 20 } })
  console.log('当前工作空间', sessionResponse.data.data.tenant_code)
  console.log('当前设备范围', devicesResponse.data.data)`,
      Python:
        `session_response = requests.get(f'{BASE_URL}/auth/session', headers=headers, timeout=15)
session_response.raise_for_status()
devices_response = requests.get(
    f'{BASE_URL}/devices',
    headers=headers,
    params={'page': 1, 'pageSize': 20},
    timeout=15,
)
devices_response.raise_for_status()
print('当前工作空间', session_response.json()['data']['tenant_code'])
print('当前设备范围', devices_response.json()['data'])`,
    },
  },
  {
    key: 'template-import',
    title: '模板导入',
    category: '应用模板',
    description: '一键导入模板到低代码编辑器。',
    scenarios: ['模板导入', '场景联动配置'],
    operationType: '写操作',
    executionNote: '运行后会在当前工作空间创建真实应用项目，请先确认项目名称并避免重复导入。',
    code: {
      JavaScript:
        `const response = await request.post('/templates/lighting-center/import', {
    project_name: '照明中控应用',
    target_type: 'H5',
  })
  console.log(response.data)`,
      Python:
        `response = requests.post(
    f'{BASE_URL}/templates/lighting-center/import',
    headers=headers,
    json={'project_name': '照明中控应用', 'target_type': 'H5'},
    timeout=15,
)
response.raise_for_status()
print(response.json())`,
    },
  },
  {
    key: 'audit-log',
    title: '审计追踪',
    category: '权限安全',
    description: '查询用户关键操作的审计日志，需具备审计查看权限。',
    scenarios: ['安防监控面板', '权限安全'],
    operationType: '只读',
    code: {
      JavaScript:
        "const response = await request.get('/audit/logs', { params: { page: 1, pageSize: 20 } }); console.log(response.data)",
      Python:
        `response = requests.get(
    f'{BASE_URL}/audit/logs',
    headers=headers,
    params={'page': 1, 'pageSize': 20},
    timeout=15,
)
response.raise_for_status()
print(response.json())`,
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
          item.description.toLowerCase().includes(value) ||
          item.scenarios.some((scenario) => scenario.toLowerCase().includes(value))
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

    const copied = await copyTextToClipboard(buildExampleCode(selectedExample, language))
    if (copied) {
      message.success('代码已复制到剪贴板')
      return
    }

    message.error('代码复制失败，请在代码预览区手动选择内容')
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
              placeholder="搜索场景、分类或关键词"
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
            />
            <List
              className="developer-example-list"
              rowKey="key"
              dataSource={filteredExamples}
              renderItem={(item) => (
                <List.Item
                  className={`debugger-preset debugger-preset--compact ${item.key === selectedExample?.key ? 'debugger-preset--active' : ''}`}
                  onClick={() => setSelectedKey(item.key)}
                >
                  <div className="debugger-preset__body">
                    <div className="debugger-preset__main">
                      <div className="debugger-preset__compact-row">
                        <Tag color="blue" className="debugger-method-tag developer-example-tag">
                          {item.category}
                        </Tag>
                        <Typography.Text strong className="debugger-preset__compact-title" ellipsis={{ tooltip: item.title }}>
                          {item.title}
                        </Typography.Text>
                        <Typography.Text className="debugger-preset__compact-path" ellipsis={{ tooltip: item.description }}>
                          {item.description}
                        </Typography.Text>
                        <Space size={2} className="debugger-preset__compact-icons">
                          <CodeOutlined style={{ color: '#1677ff' }} />
                        </Space>
                      </div>
                    </div>
                  </div>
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
                  <Tag color={selectedExample.operationType === '写操作' ? 'warning' : selectedExample.operationType === '实时连接' ? 'processing' : 'success'}>
                    {selectedExample.operationType}
                  </Tag>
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

              {selectedExample.executionNote ? (
                <Alert showIcon type="warning" message="运行前核对" description={selectedExample.executionNote} />
              ) : null}

              <CodePreview
                title="完整代码示例"
                code={buildExampleCode(selectedExample, language)}
                language={language === 'JavaScript' ? 'javascript' : 'python'}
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
