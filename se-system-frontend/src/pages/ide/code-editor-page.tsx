import { CodeOutlined, CopyOutlined, ReloadOutlined, RightOutlined } from '@ant-design/icons'
import { ProCard, StatisticCard } from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, Button, Space, Tag, Typography, message } from 'antd'
import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'

import { getRequestErrorDescription } from '../../lib/request'
import { getAmisProjectPage } from '../../services/amis'
import { listProjects } from '../../services/projects'
import { useAuthStore } from '../../stores/auth-store'

const ONLINE_IDE_URL = 'http://42.240.132.79:8443/'
const ONLINE_IDE_SESSION_INIT_PATH = '/api/v1/ide/session-init'

// 合同第22、23条：代码编辑器页直接接入真实在线 IDE，提供可用的专业开发环境入口。
export function CodeEditorPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const [iframeKey, setIframeKey] = useState(0)
  const accessToken = useAuthStore((state) => state.accessToken)
  const requestedProjectId = Number(searchParams.get('projectId') ?? '0')
  const latestProjectQuery = useQuery({
    queryKey: ['code-editor-latest-project'],
    queryFn: () => listProjects({ page: 1, pageSize: 1 }),
    enabled: requestedProjectId <= 0,
  })
  const effectiveProjectId = useMemo(() => {
    if (requestedProjectId > 0) {
      return requestedProjectId
    }

    return latestProjectQuery.data?.items?.[0]?.id ?? 0
  }, [latestProjectQuery.data?.items, requestedProjectId])
  const projectPageQuery = useQuery({
    queryKey: ['code-editor-project-page', effectiveProjectId],
    queryFn: () => getAmisProjectPage(effectiveProjectId),
    enabled: effectiveProjectId > 0,
  })
  const projectName = projectPageQuery.data?.project.name ?? '未选择项目'
  const targetType = projectPageQuery.data?.project.target_type ?? '--'
  const componentCount = projectPageQuery.data?.component_count ?? 0
  const onlineIDEEntryURL = useMemo(() => {
    if (!accessToken) {
      return ''
    }
    return `${ONLINE_IDE_SESSION_INIT_PATH}?access_token=${encodeURIComponent(accessToken)}`
  }, [accessToken])

  useEffect(() => {
    if (requestedProjectId <= 0 && effectiveProjectId > 0) {
      setSearchParams({ projectId: String(effectiveProjectId) }, { replace: true })
    }
  }, [effectiveProjectId, requestedProjectId, setSearchParams])

  const handleCopyAddress = async () => {
    await navigator.clipboard.writeText(ONLINE_IDE_URL)
    message.success('在线 IDE 地址已复制')
  }

  const handleOpenNewTab = () => {
    if (!onlineIDEEntryURL) {
      message.error('当前未获取到登录态，无法自动进入在线 IDE')
      return
    }
    window.open(onlineIDEEntryURL, '_blank', 'noopener,noreferrer')
    message.success('已在新标签页打开在线 IDE')
  }

  const handleReload = () => {
    setIframeKey((currentValue) => currentValue + 1)
    message.success('已刷新在线 IDE 视图')
  }

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: '当前项目', value: projectName }} />
        <StatisticCard statistic={{ title: '目标产物', value: targetType }} />
        <StatisticCard statistic={{ title: '低代码组件', value: componentCount, suffix: '个' }} />
        <StatisticCard statistic={{ title: '页面能力', value: '在线 IDE', description: '真实开发环境' }} />
      </div>

      {projectPageQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="当前无法读取项目绑定信息"
          description={getRequestErrorDescription(projectPageQuery.error, '请先返回低代码编辑器确认项目绑定状态')}
        />
      ) : null}

      <ProCard split="vertical" gutter={16} title="在线 IDE 使用说明">
        <ProCard colSpan="33.3%" title="真实开发环境">
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text type="secondary">
              当前代码编辑器页不再使用演示态 Monaco，而是通过平台后端中转页自动提交默认密码后，再接入可实际开发的在线 IDE，支持真实文件浏览、代码编辑、插件能力与工作区操作。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="success">真实在线 IDE</Tag>
              <Tag color="blue">路径：/ide/code-editor</Tag>
              {effectiveProjectId > 0 ? <Tag>项目 ID：{effectiveProjectId}</Tag> : null}
            </Space>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="能力覆盖说明">
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text type="secondary">
              该页面用于承接 Web 端 IDE、代码高亮、补全、错误提示、格式化等能力；优先推荐新标签页打开在线 IDE，避免浏览器第三方 iframe 登录策略影响演示稳定性。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="gold">Web 端 IDE</Tag>
              <Tag color="processing">高亮 / 补全 / 格式化</Tag>
            </Space>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="推荐演示动作">
          <Space direction="vertical" size={12} style={{ width: '100%' }}>
            <Typography.Text type="secondary">
              当前页面保留嵌入视图作为辅助展示，但默认推荐使用“新标签页打开”进入完整 IDE；复制地址与刷新动作用于辅助联调与问题恢复。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Button type="primary" icon={<RightOutlined />} onClick={handleOpenNewTab}>
                推荐：新标签页打开
              </Button>
              <Button icon={<CopyOutlined />} onClick={() => void handleCopyAddress()}>
                复制 IDE 地址
              </Button>
              <Button icon={<ReloadOutlined />} onClick={handleReload}>
                刷新嵌入视图
              </Button>
            </Space>
          </Space>
        </ProCard>
      </ProCard>

      <Alert
        showIcon
        type={accessToken ? 'warning' : 'error'}
        message={accessToken ? '嵌入视图可能受浏览器策略影响，默认建议新标签页打开' : '当前未获取到平台登录态'}
        description={accessToken
          ? '当前页面会尝试自动登录后在 iframe 中加载公网 IDE，但部分浏览器会拦截第三方 iframe 登录态。建议优先点击“推荐：新标签页打开”进入完整在线 IDE。'
          : '在线 IDE 自动登录依赖当前平台 access token。请先完成平台登录后，再进入代码编辑器页。'}
      />

      <ProCard
        title="真实在线 IDE"
        extra={
          <Space size={8} wrap>
            <Tag color="blue">在线开发</Tag>
            <Tag>{ONLINE_IDE_URL}</Tag>
            <Button icon={<CopyOutlined />} onClick={() => void handleCopyAddress()}>
              复制地址
            </Button>
            <Button icon={<ReloadOutlined />} onClick={handleReload}>
              刷新
            </Button>
            <Button type="primary" icon={<CodeOutlined />} onClick={handleOpenNewTab}>
              推荐：新标签页打开
            </Button>
          </Space>
        }
      >
        <div
          style={{
            borderRadius: 16,
            overflow: 'hidden',
            border: '1px solid #f0f0f0',
            background: '#0f172a',
          }}
        >
          <iframe
            key={iframeKey}
            src={onlineIDEEntryURL || 'about:blank'}
            title="真实在线 IDE"
            style={{ width: '100%', height: '820px', border: 'none', display: 'block', background: '#fff' }}
          />
        </div>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="50%" title="页面说明">
          <Space direction="vertical" size={10} style={{ width: '100%' }}>
            <Typography.Text type="secondary">
              当前页面已直接嵌入真实在线 IDE，适合作为代码开发主入口；但由于公网 IDE 登录态可能受浏览器第三方 iframe 策略影响，默认建议使用“推荐：新标签页打开”进入完整 IDE。
            </Typography.Text>
            <Typography.Text type="secondary">
              当前项目：{projectName}；在线 IDE 地址：{ONLINE_IDE_URL}
            </Typography.Text>
          </Space>
        </ProCard>
        <ProCard colSpan="50%" title="联动动作">
          <Space direction="vertical" size={10} style={{ width: '100%' }}>
            <Button icon={<CodeOutlined />} onClick={() => navigate(effectiveProjectId > 0 ? `/ide/editor?projectId=${effectiveProjectId}` : '/ide/editor')}>
              返回低代码编辑器
            </Button>
            <Button icon={<RightOutlined />} onClick={() => navigate(effectiveProjectId > 0 ? `/ide/preview?projectId=${effectiveProjectId}` : '/ide/preview')}>
              打开实时预览
            </Button>
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  )
}
