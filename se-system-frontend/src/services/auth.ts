import { request } from '../lib/request'
import type { ApiResponse, AuthUser, LoginResponse, TokenPair } from '../types/api'

export interface LoginPayload {
  username: string
  password: string
}

export function login(payload: LoginPayload) {
  return request
    .post<ApiResponse<LoginResponse>>('/auth/login', payload)
    .then((response) => response.data.data)
}

export function refreshToken(refreshTokenValue: string) {
  return request
    .post<ApiResponse<TokenPair>>('/auth/refresh', {
      refresh_token: refreshTokenValue,
    })
    .then((response) => response.data.data)
}

export function getSessionUser() {
  return request
    .get<ApiResponse<AuthUser>>('/auth/session')
    .then((response) => response.data.data)
}

export function logout(refreshTokenValue: string | null) {
  return request.post<ApiResponse<{
    refresh_token_revoked: boolean
    access_token_revoked: boolean
  }>>('/auth/logout', {
    refresh_token: refreshTokenValue ?? '',
  }, {
    timeout: 3000,
  })
}
