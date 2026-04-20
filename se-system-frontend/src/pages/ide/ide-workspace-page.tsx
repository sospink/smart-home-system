import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { Button, List, Space, Tag, Typography } from 'antd'

const componentLibrary = [
  '设备列表',
  '实时状态卡',
  '告警时间线',
  '场景执行按钮',
  '楼层分区面板',
  '数据趋势卡片',
]

export function IdeWorkspacePage() {
  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '当前阶段', value: '前端壳完成', description: '低代码工作台外层已就位' }} />
        <StatisticCard statistic={{ title: '待接入内核', value: 'Puck + Monaco', description: '白名单内核后续接入' }} />
        <StatisticCard statistic={{ title: '当前外层规范', value: 'Ant Pro', description: '标题、侧栏、属性区保持统一' }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard title="组件资产区" colSpan="24%">
          <List
            dataSource={componentLibrary}
            renderItem={(item) => (
              <List.Item actions={[<Tag color="processing" key={item}>待接入</Tag>]}>
                {item}
              </List.Item>
            )}
          />
        </ProCard>
        <ProCard title="画布内核占位区" colSpan="52%">
          <div className="workspace-panel">
            <div className="workspace-panel__toolbar">
              <Space>
                <Tag color="blue">IDE 壳子</Tag>
                <Typography.Text style={{ color: '#e2e8f0' }}>
                  后续在这里接入 Puck / Monaco / react-flow 内核
                </Typography.Text>
              </Space>
              <Space>
                <Button size="small" type="primary">
                  预览
                </Button>
                <Button size="small">保存草稿</Button>
              </Space>
            </div>
            <div className="workspace-panel__editor">
              {'// 当前为低代码工作台外层壳，占位用于确保合同路径、导航与工作台结构可验收。\n'}
              {'const page = {\n'}
              {'  name: "设备看板",\n'}
              {'  layout: "desktop-only",\n'}
              {'  sections: ["筛选条", "主画布", "属性面板"],\n'}
              {'  next: "接入 Puck / Monaco 编辑内核"\n'}
              {'}'}
            </div>
          </div>
        </ProCard>
        <ProCard title="属性面板" colSpan="24%">
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Tag color="gold">白名单内核例外</Tag>
            <Typography.Paragraph type="secondary">
              即使后续接入拖拽画布和代码编辑器，外层属性面板、工具栏、弹层和页面容器仍然保持
              Ant Design Pro 体系，避免整页脱离统一规范。
            </Typography.Paragraph>
            <Button type="primary" block>
              打开组件属性
            </Button>
            <Button block>打开发布流程</Button>
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  )
}
