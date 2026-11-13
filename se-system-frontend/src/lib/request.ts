import axios, {
  type AxiosInstance,
  type AxiosResponse,
  type InternalAxiosRequestConfig,
} from 'axios'

import {
  reportBackendChecking,
  reportBackendReachable,
  reportBackendUnreachable,
  reportBrowserConnectivity,
} from './platform-connectivity'
import { useAuthStore } from '../stores/auth-store'
import type { ApiResponse, TokenPair } from '../types/api'

interface RequestErrorPayload {
  message?: string
  error?: string
}

interface RetryableRequestConfig extends InternalAxiosRequestConfig {
  _retryAfterRefresh?: boolean
}

interface AuthInterceptorOptions {
  isUnauthorizedResponse?: (response: AxiosResponse) => boolean
}

const apiBaseURL = import.meta.env.VITE_API_BASE_URL ?? '/api/v1'

function resolvePlatformHealthURL() {
  const baseURL = new URL(apiBaseURL, window.location.origin)
  baseURL.pathname = baseURL.pathname.replace(/\/api\/v1\/?$/, '/healthz')
  baseURL.search = ''
  baseURL.hash = ''
  return baseURL.toString()
}

const platformHealthURL = resolvePlatformHealthURL()

const request = axios.create({
  baseURL: apiBaseURL,
  timeout: 15000,
})

const tokenRefreshRequest = axios.create({
  baseURL: apiBaseURL,
  timeout: 15000,
})

let tokenRefreshPromise: Promise<TokenPair> | null = null

function isAuthenticationRequest(url?: string) {
  return url?.includes('/auth/login') || url?.includes('/auth/refresh')
}

function currentApplicationPath() {
  return `${window.location.pathname}${window.location.search}${window.location.hash}`
}

function redirectToLogin() {
  if (window.location.pathname === '/login') {
    return
  }

  const loginURL = new URL('/login', window.location.origin)
  loginURL.searchParams.set('from', currentApplicationPath())
  window.location.replace(`${loginURL.pathname}${loginURL.search}`)
}

function endExpiredSession() {
  useAuthStore.getState().clearSession()
  redirectToLogin()
}

function refreshAccessToken() {
  if (tokenRefreshPromise) {
    return tokenRefreshPromise
  }

  const refreshTokenValue = useAuthStore.getState().refreshToken
  if (!refreshTokenValue) {
    return Promise.reject(new Error('当前登录会话缺少刷新令牌'))
  }

  tokenRefreshPromise = tokenRefreshRequest
    .post<ApiResponse<TokenPair>>('/auth/refresh', {
      refresh_token: refreshTokenValue,
    })
    .then((response) => {
      reportBackendReachable()
      const currentSession = useAuthStore.getState()
      if (currentSession.refreshToken !== refreshTokenValue || !currentSession.accessToken) {
        throw new Error('当前登录会话已结束')
      }

      const tokens = response.data.data
      currentSession.updateTokens(tokens)
      return tokens
    })
    .catch((error) => {
      reportRequestConnectivity(error)
      throw error
    })
    .finally(() => {
      tokenRefreshPromise = null
    })

  return tokenRefreshPromise
}

function isTransientConnectivityError(error: unknown) {
  return axios.isAxiosError(error) && (!error.response || error.response.status >= 500)
}

function reportRequestConnectivity(error: unknown) {
  if (!axios.isAxiosError(error)) {
    return
  }

  if (error.response) {
    if (error.response.status >= 500) {
      void probePlatformService()
      return
    }
    reportBackendReachable()
    return
  }

  if (error.code !== 'ERR_CANCELED') {
    reportBrowserConnectivity(navigator.onLine)
    reportBackendUnreachable()
  }
}

export async function probePlatformService() {
  reportBrowserConnectivity(navigator.onLine)
  if (!navigator.onLine) {
    return false
  }

  reportBackendChecking(true)
  try {
    const response = await fetch(platformHealthURL, {
      cache: 'no-store',
      headers: { Accept: 'application/json' },
      signal: AbortSignal.timeout(5_000),
    })
    if (!response.ok) {
      throw new Error(`平台健康检查返回 HTTP ${response.status}`)
    }

    reportBackendReachable()
    return true
  } catch {
    reportBackendUnreachable()
    return false
  } finally {
    reportBackendChecking(false)
  }
}

async function retryRequestAfterRefresh(
  instance: AxiosInstance,
  originalRequest: RetryableRequestConfig,
) {
  if (originalRequest._retryAfterRefresh) {
    endExpiredSession()
    throw new Error('登录会话已失效，请重新登录')
  }

  originalRequest._retryAfterRefresh = true

  try {
    await refreshAccessToken()
    return instance(originalRequest)
  } catch (error) {
    // 瞬时断网或服务异常不得清除有效登录态，恢复后由原页面重新拉取数据。
    if (!isTransientConnectivityError(error)) {
      endExpiredSession()
    }
    throw error
  }
}

export function attachAuthenticatedInterceptors(
  instance: AxiosInstance,
  options: AuthInterceptorOptions = {},
) {
  instance.interceptors.request.use((config) => {
    const { accessToken, user } = useAuthStore.getState()
    if (accessToken) {
      config.headers.Authorization = `Bearer ${accessToken}`
    }

    if (user?.tenant_code) {
      config.headers['X-Workspace-ID'] = user.tenant_code
    }

    return config
  })

  instance.interceptors.response.use(
    async (response) => {
      reportBackendReachable()
      if (
        options.isUnauthorizedResponse?.(response) &&
        !isAuthenticationRequest(response.config.url)
      ) {
        return retryRequestAfterRefresh(
          instance,
          response.config as RetryableRequestConfig,
        )
      }

      return response
    },
    async (error) => {
      reportRequestConnectivity(error)
      const originalRequest = error.config as RetryableRequestConfig | undefined
      if (
        error.response?.status !== 401 ||
        !originalRequest ||
        isAuthenticationRequest(originalRequest.url)
      ) {
        return Promise.reject(error)
      }

      return retryRequestAfterRefresh(instance, originalRequest)
    },
  )
}

attachAuthenticatedInterceptors(request)

export { request }

export function getRequestErrorStatus(error: unknown) {
  if (axios.isAxiosError(error)) {
    return error.response?.status
  }

  return undefined
}

export function getRequestErrorMessage(error: unknown, fallback: string) {
  if (axios.isAxiosError<RequestErrorPayload>(error)) {
    const payload = error.response?.data
    if (payload?.message) {
      return payload.message
    }

    if (payload?.error) {
      return payload.error
    }

    if (!error.response) {
      if (typeof navigator !== 'undefined' && !navigator.onLine) {
        return '当前设备网络连接已断开'
      }

      if (error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT') {
        return '请求超时，平台服务暂未响应'
      }

      return '暂时无法连接平台服务'
    }

    if (error.message) {
      return error.message
    }
  }

  return fallback
}

export function getRequestErrorDescription(error: unknown, fallback: string) {
  const message = getRequestErrorMessage(error, fallback)
  const status = getRequestErrorStatus(error)

  if (status === 401) {
    return `${message}，请重新登录后重试。`
  }

  if (status === 403) {
    return `${message}，请切换具备对应权限的角色或工作空间后重试。`
  }

  return message
}
