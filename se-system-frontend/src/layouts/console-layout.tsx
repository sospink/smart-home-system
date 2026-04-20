import { LogoutOutlined } from '@ant-design/icons'
import { PageContainer, ProLayout } from '@ant-design/pro-components'
import { Avatar, Button, Tag, Typography } from 'antd'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'

import { appMenuItems, findMenuItemByPath, getMenuEntryPath } from '../config/menu'
import { useAuthStore } from '../stores/auth-store'

export function ConsoleLayout() {
  const location = useLocation()
  const navigate = useNavigate()
  const user = useAuthStore((state) => state.user)
  const clearSession = useAuthStore((state) => state.clearSession)

  const currentMenu = findMenuItemByPath(location.pathname)
  const currentTitle =
    location.pathname === '/admin/dashboard'
      ? '管理控制台首页'
      : location.pathname === '/admin/system/deployment'
        ? '部署模式配置'
      : currentMenu?.name ?? '工作台'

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
              <Avatar size={32} style={{ backgroundColor: '#1677ff' }}>
                {user?.display_name?.slice(0, 1) ?? '管'}
              </Avatar>
              <div className="layout-user-badge__meta">
                <Typography.Text strong className="layout-user-badge__name">
                  {user?.display_name ?? '未登录'}
                </Typography.Text>
                <Typography.Text
                  type="secondary"
                  className="layout-user-badge__workspace"
                >
                  {user?.workspace_name ?? '未选择工作空间'}
                </Typography.Text>
              </div>
              <Tag color="blue" bordered={false} className="layout-user-badge__role">
                {user?.role_code === 'admin' ? '管理员' : user?.role_code ?? '访客'}
              </Tag>
            </div>
            <Button
              key="logout"
              type="text"
              icon={<LogoutOutlined />}
              className="layout-header-logout"
              onClick={() => {
                clearSession()
                navigate('/login', { replace: true })
              }}
            >
              退出登录
            </Button>
          </div>,
        ]}
      >
        <PageContainer title={currentTitle}>
          <Outlet />
        </PageContainer>
      </ProLayout>
    </div>
  )
}
