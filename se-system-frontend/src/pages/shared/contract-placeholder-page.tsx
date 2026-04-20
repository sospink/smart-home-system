import { InfoCircleOutlined } from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Alert, Button, Empty, Space, Typography } from 'antd'
import { useLocation, useNavigate } from 'react-router-dom'

import { findMenuItemByPath } from '../../config/menu'

export function ContractPlaceholderPage() {
  const location = useLocation()
  const navigate = useNavigate()
  const currentMenu = findMenuItemByPath(location.pathname)

  if (!currentMenu) {
    return <Empty description="当前页面暂未纳入平台导航。" />
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '所属模块', value: currentMenu.parentName ?? '未归类' }} />
        <StatisticCard statistic={{ title: '当前页面', value: currentMenu.name }} />
        <StatisticCard statistic={{ title: '当前状态', value: '建设中' }} />
        <StatisticCard statistic={{ title: '下一步', value: '补齐交互', description: '后续继续完善真实能力' }} />
      </div>

      <Alert
        showIcon
        type="info"
        icon={<InfoCircleOutlined />}
        message="当前页面仍在持续建设中"
        description="本页当前用于承接导航入口，后续会继续补充业务交互与真实能力。"
      />

      <ProCard title={currentMenu.name}>
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {currentMenu.description ?? '当前页面已纳入平台功能结构，后续将继续补充。'}
          </Typography.Paragraph>
          <Typography.Text>页面路径：{location.pathname}</Typography.Text>
          <Button type="primary" onClick={() => navigate('/admin/dashboard')}>
            返回统一管理控制台
          </Button>
        </Space>
      </ProCard>
    </Space>
  )
}
