import { request } from '../lib/request'
import type { ApiResponse, OnlineIDESessionTicket, OnlineIDEStatus } from '../types/api'

export function getOnlineIDEStatus() {
  return request.get<ApiResponse<OnlineIDEStatus>>('/ide/status').then((response) => response.data.data)
}

export function createOnlineIDESessionTicket() {
  return request
    .post<ApiResponse<OnlineIDESessionTicket>>('/ide/session-ticket')
    .then((response) => response.data.data)
}
