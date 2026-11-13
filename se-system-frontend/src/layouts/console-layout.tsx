import { LogoutOutlined } from '@ant-design/icons'
import { PageContainer, ProLayout } from '@ant-design/pro-components'
import { useQueryClient } from '@tanstack/react-query'
import { Avatar, Button, Tag, Typography } from 'antd'
import { useEffect, useState } from 'react'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'

import { appMenuItems, findMenuItemByPath, getMenuEntryPath } from '../config/menu'
import { PlatformConnectivityAlert } from '../components/common/platform-connectivity-alert'
import { logout } from '../services/auth'
import { useActiveProjectStore } from '../stores/active-project-store'
import { useAuthStore } from '../stores/auth-store'

export function ConsoleLayout() {
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const user = useAuthStore((state) => state.user)
  const refreshToken = useAuthStore((state) => state.refreshToken)
  const clearSession = useAuthStore((state) => state.clearSession)
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId)
  const [loggingOut, setLoggingOut] = useState(false)

  async function handleLogout() {
    if (loggingOut) {
      return
    }

    setLoggingOut(true)
    await queryClient.cancelQueries()
    try {
      await logout(refreshToken)
    } catch {
      // 网络异常时仍清理本地状态，避免用户被困在正在退出的页面。
    } finally {
      queryClient.clear()
      setActiveProjectId(null)
      clearSession()
      navigate('/login', { replace: true })
    }
  }

  const currentMenu = findMenuItemByPath(location.pathname)
  const currentTitle =
    location.pathname === '/admin/dashboard'
      ? '管理控制台首页'
      : location.pathname === '/admin/system/deployment'
        ? '部署模式配置'
        : currentMenu?.name ??
          (/^\/ide\/templates\/[^/]+$/.test(location.pathname) ? '模板详情' : '工作台')

  useEffect(() => {
    document.title = `${currentTitle} - 工业级全屋智能中枢控制系统`
  }, [currentTitle])

  return (
    <div className="app-shell">
      <ProLayout
        title="工业级全屋智能中枢控制系统"
        logo="/favicon.svg"
        layout="mix"
        contentWidth="Fluid"
        fixedHeader
        fixSiderbar
        siderWidth={272}
        splitMenus={false}
        location={{ pathname: location.pathname }}
        route={{ routes: appMenuItems }}
        menuItemRender={(item, dom) =>
          getMenuEntryPath(item) ? <Link to={getMenuEntryPath(item)!}>{dom}</Link> : dom
        }
        headerTitleRender={(logo, title) => (
          <div
            className="layout-title-entry"
            onClick={() => navigate('/admin/dashboard')}
          >
            {logo}
            <Typography.Text strong style={{ color: '#0f172a' }}>
              {title}
            </Typography.Text>
          </div>
        )}
        actionsRender={() => [
          <div key="header-actions" className="layout-header-actions">
            <div className="layout-user-badge">
              <Avatar size={36} className="layout-user-badge__avatar">
                {user?.display_name?.slice(0, 1) ?? '管'}
              </Avatar>
              <div className="layout-user-badge__meta">
                <div className="layout-user-badge__name-row">
                  <Typography.Text strong className="layout-user-badge__name">
                    {user?.display_name ?? '未登录'}
                  </Typography.Text>
                  <Tag color="blue" bordered={false} className="layout-user-badge__role">
                    {user?.role_code === 'admin' ? '管理员' : user?.role_code ?? '访客'}
                  </Tag>
                </div>
                <Typography.Text
                  type="secondary"
                  className="layout-user-badge__workspace"
                >
                  {user?.workspace_name ?? '未选择工作空间'}
                </Typography.Text>
              </div>
            </div>
            <Button
              key="logout"
              type="text"
              icon={<LogoutOutlined />}
              className="layout-header-logout"
              loading={loggingOut}
              onClick={() => void handleLogout()}
            >
              退出登录
            </Button>
          </div>,
        ]}
      >
        <PageContainer title={currentTitle}>
          <PlatformConnectivityAlert />
          <Outlet />
        </PageContainer>
      </ProLayout>
    </div>
  )
}
