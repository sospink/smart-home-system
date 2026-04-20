import axios from 'axios'

import { useAuthStore } from '../stores/auth-store'

interface RequestErrorPayload {
  message?: string
  error?: string
}

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? '/api/v1',
  timeout: 15000,
})

request.interceptors.request.use((config) => {
  const { accessToken, user } = useAuthStore.getState()
  const token = accessToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }

  if (user?.tenant_code) {
    config.headers['X-Workspace-ID'] = user.tenant_code
  }

  return config
})

request.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().clearSession()
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    }

    return Promise.reject(error)
  },
)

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
