import { CodeOutlined, ReloadOutlined, RightOutlined } from '@ant-design/icons'
import { ProCard } from '@ant-design/pro-components'
import { useQuery } from '@tanstack/react-query'
import { Alert, App, Button, Empty, Space, Tag, Typography } from 'antd'
import { useMemo, useState, useSyncExternalStore } from 'react'

import { chooseExternalNavigation } from '../../lib/external-navigation'
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from '../../lib/platform-connectivity'
import { getRequestErrorDescription } from '../../lib/request'
import { createOnlineIDESessionTicket, getOnlineIDEStatus } from '../../services/ide'
import { useAuthStore } from '../../stores/auth-store'

const ONLINE_IDE_SESSION_INIT_PATH = '/api/v1/ide/session-init'

// 合同第22、23条：代码编辑器页直接接入真实在线 IDE，提供可用的专业开发环境入口。
export function CodeEditorPage() {
  const { message, modal } = App.useApp()
  const [iframeKey, setIframeKey] = useState(0)
  const accessToken = useAuthStore((state) => state.accessToken)
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  )
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable
  const ideStatusQuery = useQuery({
    queryKey: ['online-ide-status'],
    queryFn: getOnlineIDEStatus,
    enabled: platformReachable,
  })
  const ideTicketQuery = useQuery({
    queryKey: ['online-ide-session-ticket', accessToken],
    queryFn: createOnlineIDESessionTicket,
    enabled: Boolean(platformReachable && accessToken && ideStatusQuery.data?.configured && ideStatusQuery.data.available),
    staleTime: Number.POSITIVE_INFINITY,
    retry: false,
  })
  const onlineIDEEntryURL = useMemo(() => {
    if (!platformReachable || !ideTicketQuery.data?.ticket) {
      return ''
    }
    const initPath = ideTicketQuery.data.session_init_url || ONLINE_IDE_SESSION_INIT_PATH
    return `${initPath}?ticket=${encodeURIComponent(ideTicketQuery.data.ticket)}`
  }, [ideTicketQuery.data, platformReachable])
  const ideUnavailable = !platformReachable || ideStatusQuery.isError
  const ideConfigured = !ideUnavailable && ideStatusQuery.data?.configured === true
  const ideAvailable = ideConfigured && ideStatusQuery.data?.available === true
  const canOpenIDE = Boolean(platformReachable && accessToken && ideAvailable)
  const sampleFiles = ideUnavailable ? [] : ideStatusQuery.data?.sample_files ?? []
  const capabilities = ideUnavailable ? [] : ideStatusQuery.data?.capabilities ?? []

  const handleOpenNewTab = async () => {
    if (!platformReachable) {
      message.warning('平台服务暂不可达，当前无法打开在线 IDE')
      return
    }
    if (!accessToken) {
      message.error('当前未获取到登录态，无法自动进入在线 IDE')
      return
    }
    if (!ideAvailable) {
      message.error(ideStatusQuery.data?.status_message || '在线 IDE 当前不可用')
      return
    }
    try {
      const session = await createOnlineIDESessionTicket()
      const entryURL = `${session.session_init_url || ONLINE_IDE_SESSION_INIT_PATH}?ticket=${encodeURIComponent(session.ticket)}`
      chooseExternalNavigation(modal, entryURL, '在线 IDE')
    } catch (error) {
      message.error(getRequestErrorDescription(error, '生成在线 IDE 临时入口失败'))
    }
  }

  const handleReload = async () => {
    if (!platformReachable) {
      message.warning('平台服务暂不可达，当前无法刷新在线 IDE')
      return
    }
    const statusResult = await ideStatusQuery.refetch()
    if (!statusResult.data?.available) {
      message.error(getRequestErrorDescription(statusResult.error, statusResult.data?.status_message || '在线 IDE 当前不可用'))
      return
    }
    const result = await ideTicketQuery.refetch()
    if (!result.data) {
      message.error(getRequestErrorDescription(result.error, '刷新在线 IDE 登录票据失败'))
      return
    }
    setIframeKey((currentValue) => currentValue + 1)
    message.success('已刷新在线 IDE 视图')
  }

  return (
    <Space direction="vertical" size={12} style={{ width: '100%' }}>
      <ProCard
        title="在线代码编辑器"
        extra={
          <Space size={8} wrap>
            <Tag color={ideAvailable ? 'success' : ideStatusQuery.isLoading ? 'processing' : 'error'}>
              {ideAvailable ? 'IDE 服务可用' : ideStatusQuery.isLoading ? '正在检查 IDE' : ideUnavailable ? 'IDE 状态不可用' : ideConfigured ? 'IDE 服务不可达' : 'IDE 未配置'}
            </Tag>
            <Button disabled={!canOpenIDE} type="primary" icon={<CodeOutlined />} onClick={() => void handleOpenNewTab()}>
              新标签页打开
            </Button>
          </Space>
        }
      >
        <Space direction="vertical" size={10} style={{ width: '100%' }}>
          <Typography.Text type="secondary">服务端在线 IDE 工作区提供 Web 应用代码编辑与运行环境。</Typography.Text>
          <Space size={[8, 8]} wrap>
            {sampleFiles.map((file) => (
              <Tag key={file.path} color="blue">
                {file.language}：{file.path}
              </Tag>
            ))}
          </Space>
          <Space size={[8, 8]} wrap>
            {capabilities.map((capability) => (
              <Tag key={capability} color="processing">
                {capability}
              </Tag>
            ))}
          </Space>
          <Alert
            showIcon
            type={ideUnavailable || ideTicketQuery.isError || !accessToken || !ideAvailable ? 'error' : 'info'}
            message={
              !platformReachable
                ? '平台服务暂不可达，在线 IDE 已暂停加载'
                : ideStatusQuery.isError
                  ? '在线 IDE 配置状态读取失败'
                  : !ideAvailable
                    ? ideStatusQuery.data?.status_message || '在线 IDE 当前不可用'
                    : ideTicketQuery.isError
                ? '在线 IDE 临时会话创建失败'
                : accessToken
                  ? '嵌入视图用于页面内预览，完整编码建议新标签页打开。'
                  : '当前未获取到平台登录态，无法自动进入在线 IDE。'
            }
            description={
              ideStatusQuery.isError
                ? getRequestErrorDescription(ideStatusQuery.error, '请稍后重新加载在线 IDE。')
                : ideTicketQuery.isError
                  ? getRequestErrorDescription(ideTicketQuery.error, '请稍后重新加载在线 IDE。')
                  : undefined
            }
          />
        </Space>
      </ProCard>

      <ProCard
        title="真实在线 IDE"
        extra={
          <Space size={8} wrap>
            <Tag color="blue">在线开发</Tag>
            <Tag>{ideUnavailable ? '工作区状态不可用' : ideStatusQuery.data?.entry_label ?? '服务端在线 IDE 工作区'}</Tag>
            <Button disabled={!canOpenIDE} icon={<ReloadOutlined />} loading={ideTicketQuery.isFetching} onClick={() => void handleReload()}>
              刷新
            </Button>
            <Button disabled={!canOpenIDE} type="primary" icon={<RightOutlined />} onClick={() => void handleOpenNewTab()}>
              新标签页打开
            </Button>
          </Space>
        }
      >
        {onlineIDEEntryURL ? <div
          style={{
            borderRadius: 8,
            overflow: 'hidden',
            border: '1px solid #f0f0f0',
            background: '#0f172a',
          }}
        >
          <iframe
            key={iframeKey}
            src={onlineIDEEntryURL || 'about:blank'}
            title="真实在线 IDE"
            style={{ width: '100%', height: '760px', border: 'none', display: 'block', background: '#fff' }}
          />
        </div> : (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={ideUnavailable ? '平台服务恢复后将重新加载在线 IDE' : ideAvailable ? '正在建立在线 IDE 会话' : ideStatusQuery.data?.status_message || '在线 IDE 当前不可用'}
          />
        )}
      </ProCard>
    </Space>
  )
}
