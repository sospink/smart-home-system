import { request } from '../lib/request'
import type { ApiResponse, LoginResponse, TokenPair } from '../types/api'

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
