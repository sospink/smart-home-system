import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { App as AntdApp, ConfigProvider } from 'antd'
import zhCN from 'antd/es/locale/zh_CN'
import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'
import { useState, type PropsWithChildren } from 'react'

import { getPlatformConnectivitySnapshot } from '../lib/platform-connectivity'
import { getRequestErrorStatus } from '../lib/request'

dayjs.locale('zh-cn')
if (typeof document !== 'undefined') {
  document.documentElement.lang = 'zh-CN'
}

function shouldRetryQuery(failureCount: number, error: unknown) {
  const connectivity = getPlatformConnectivitySnapshot()
  if (!connectivity.browserOnline || !connectivity.backendReachable) {
    return false
  }

  const status = getRequestErrorStatus(error)
  if (status && status < 500) {
    return false
  }

  return failureCount < 1
}

export function AppProviders({ children }: PropsWithChildren) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            retry: shouldRetryQuery,
            refetchOnWindowFocus: false,
          },
        },
      }),
  )

  return (
    <ConfigProvider
      locale={zhCN}
      tag={{
        className: 'app-tag',
      }}
      theme={{
        token: {
          colorPrimary: '#1677ff',
          borderRadius: 12,
          fontSize: 14,
          colorBgLayout: '#f3f6fb',
        },
      }}
    >
      <AntdApp>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </AntdApp>
    </ConfigProvider>
  )
}
