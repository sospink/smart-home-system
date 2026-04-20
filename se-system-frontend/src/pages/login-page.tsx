import {
  ApartmentOutlined,
  CodeOutlined,
  DashboardOutlined,
  LockOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { useMutation } from '@tanstack/react-query'
import { Alert, App, Button, Checkbox, Form, Input, Space, Typography } from 'antd'
import { useMemo, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'

import { getRequestErrorMessage } from '../lib/request'
import { login } from '../services/auth'
import { useAuthStore } from '../stores/auth-store'

interface LoginValues {
  username: string
  password: string
  remember: boolean
}

const REMEMBERED_USERNAME_KEY = 'smart-home-system-remembered-username'

export function LoginPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const location = useLocation()
  const setSession = useAuthStore((state) => state.setSession)
  const [form] = Form.useForm<LoginValues>()
  const [loginError, setLoginError] = useState<string | null>(null)

  const rememberedUsername = useMemo(() => {
    return localStorage.getItem(REMEMBERED_USERNAME_KEY) ?? ''
  }, [])

  const featureItems = useMemo(
    () => [
      {
        key: 'console',
        icon: <DashboardOutlined />,
        title: 'Management Console',
        description: 'Centralized monitoring and control for all integrated smart home environments.',
      },
      {
        key: 'workbench',
        icon: <CodeOutlined />,
        title: 'Low-code Workbench',
        description: 'Rapid deployment of custom logic and automation workflows with minimal coding.',
      },
      {
        key: 'screen',
        icon: <ApartmentOutlined />,
        title: 'Digital Twin Screen',
        description: 'Real-time visualization of assets and data streams for enhanced observability.',
      },
    ],
    [],
  )

  const loginMutation = useMutation({
    mutationFn: (values: LoginValues) => login({ username: values.username, password: values.password }),
    onMutate: () => {
      setLoginError(null)
    },
    onSuccess: (payload, variables) => {
      setSession({
        access_token: payload.token.access_token,
        refresh_token: payload.token.refresh_token,
        user: payload.user,
      })
      if (variables.remember) {
        localStorage.setItem(REMEMBERED_USERNAME_KEY, variables.username)
      } else {
        localStorage.removeItem(REMEMBERED_USERNAME_KEY)
      }
      message.success('登录成功，正在进入管理控制台')
      navigate((location.state as { from?: string } | null)?.from ?? '/admin/users', {
        replace: true,
      })
    },
    onError: (error) => {
      const errorMessage = getRequestErrorMessage(error, '账号或密码错误，请重新输入')
      setLoginError(errorMessage)
    },
  })

  const handleForgotPassword = () => {
    message.info('请联系系统管理员重置密码')
  }

  return (
    <div className="login-page login-page--redesign">
      <section className="login-page__hero login-page__hero--brand">
        <div className="login-page__brand-bar">
          <div className="login-page__brand-mark">
            <span className="login-page__brand-mark-main" />
            <span className="login-page__brand-mark-sub" />
          </div>
          <span className="login-page__brand-name">工业级全屋智能中枢平台</span>
        </div>

        <div className="login-page__hero-main">
          <Typography.Title level={1}>工业级全屋智能中枢平台</Typography.Title>
          <Typography.Paragraph>
            统一接入设备、应用、开发与运维的桌面端控制中心
          </Typography.Paragraph>
        </div>

        <div className="login-page__feature-list">
          {featureItems.map((item) => (
            <div key={item.key} className="login-page__feature-item">
              <div className="login-page__feature-icon">{item.icon}</div>
              <div>
                <div className="login-page__feature-title">{item.title}</div>
                <div className="login-page__feature-description">{item.description}</div>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="login-page__panel login-page__panel--form">
        <div className="login-page__form-shell">
          <Space direction="vertical" size={24} style={{ width: '100%' }}>
            <div>
              <Typography.Title level={2} className="login-page__form-title">
                登录到您的账号
              </Typography.Title>
              <Typography.Paragraph type="secondary" className="login-page__form-subtitle">
                请使用企业账号登录以继续
              </Typography.Paragraph>
            </div>

            <Alert
              type="info"
              showIcon
              icon={<SafetyCertificateOutlined />}
              message="默认账号：admin"
              description="默认密码请查看后端本地配置或启动时的引导说明。"
            />

            <Form<LoginValues>
              form={form}
              layout="vertical"
              initialValues={{
                username: rememberedUsername || 'admin',
                password: '',
                remember: Boolean(rememberedUsername),
              }}
              onValuesChange={() => {
                if (loginError) {
                  setLoginError(null)
                }
              }}
              onFinish={async (values) => {
                await loginMutation.mutateAsync(values)
              }}
            >
              <Form.Item<LoginValues>
                name="username"
                label="账号"
                rules={[{ required: true, message: '请输入登录账号' }]}
              >
                <Input
                  size="large"
                  prefix={<UserOutlined />}
                  placeholder="请输入登录账号"
                  autoComplete="username"
                />
              </Form.Item>

              <Form.Item<LoginValues>
                name="password"
                label="密码"
                rules={[{ required: true, message: '请输入密码' }]}
              >
                <Input.Password
                  size="large"
                  prefix={<LockOutlined />}
                  placeholder="请输入密码"
                  autoComplete="current-password"
                />
              </Form.Item>

              {loginError ? (
                <Alert
                  className="login-page__error-alert"
                  type="error"
                  showIcon
                  message={loginError}
                />
              ) : null}

              <div className="login-page__form-actions">
                <Form.Item<LoginValues> name="remember" valuePropName="checked" noStyle>
                  <Checkbox>记住账号</Checkbox>
                </Form.Item>
                <Button type="link" onClick={handleForgotPassword}>
                  忘记密码?
                </Button>
              </div>

              <Form.Item style={{ marginBottom: 0, marginTop: 28 }}>
                <Button
                  type="primary"
                  htmlType="submit"
                  size="large"
                  block
                  loading={loginMutation.isPending}
                >
                  立即登录
                </Button>
              </Form.Item>
            </Form>

            <Typography.Text type="secondary" className="login-page__copyright">
              © 2024 工业级全屋智能中枢平台 保留所有权利
            </Typography.Text>
          </Space>
        </div>
      </section>
    </div>
  )
}
