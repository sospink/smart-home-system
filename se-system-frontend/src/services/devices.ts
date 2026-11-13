import { request } from '../lib/request'
import type {
  ApiResponse,
  DeviceControlPayload,
  DeviceControlResult,
  DeviceItem,
  DeviceListParams,
  DevicePayload,
  DeviceListResult,
} from '../types/api'

export function listDevices(params: DeviceListParams) {
  return request
    .get<ApiResponse<DeviceListResult>>('/devices', { params })
    .then((response) => response.data.data)
}

export function getDevice(deviceId: number) {
  return request
    .get<ApiResponse<DeviceItem>>(`/devices/${deviceId}`)
    .then((response) => response.data.data)
}

export function createDevice(payload: DevicePayload) {
  return request
    .post<ApiResponse<DeviceItem>>('/devices', payload)
    .then((response) => response.data.data)
}

export function updateDevice(deviceId: number, payload: DevicePayload) {
  return request
    .put<ApiResponse<DeviceItem>>(`/devices/${deviceId}`, payload)
    .then((response) => response.data.data)
}

export function controlDevice(deviceId: number, payload: DeviceControlPayload) {
  return request
    .post<ApiResponse<DeviceControlResult>>(`/devices/${deviceId}/control`, payload)
    .then((response) => response.data.data)
}

export function deleteDevice(deviceId: number) {
  return request.delete<ApiResponse<undefined>>(`/devices/${deviceId}`)
}
