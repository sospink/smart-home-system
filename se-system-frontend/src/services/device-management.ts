import { request } from "../lib/request";
import type {
  ApiResponse,
  DeviceGatewayDiscoverResult,
  DeviceGatewayEventItem,
  DeviceGatewayItem,
  DeviceGatewayOverview,
  DeviceGatewayPayload,
  DeviceGatewaySyncResult,
  DeviceModelItem,
  DeviceModelListParams,
  DeviceModelPayload,
  PaginatedList,
} from "../types/api";

export function getDeviceGatewayOverview(gatewayCode?: string) {
  return request
    .get<ApiResponse<DeviceGatewayOverview>>("/device-gateway/overview", { params: { gatewayCode } })
    .then((response) => response.data.data);
}

export function createDeviceGateway(payload: DeviceGatewayPayload) {
  return request
    .post<ApiResponse<DeviceGatewayOverview>>("/device-gateway", payload)
    .then((response) => response.data.data);
}

export function listDeviceGateways() {
  return request
    .get<ApiResponse<DeviceGatewayItem[]>>("/device-gateway")
    .then((response) => response.data.data);
}

export function updateDeviceGateway(gatewayId: number, payload: DeviceGatewayPayload) {
  return request
    .put<ApiResponse<DeviceGatewayOverview>>(`/device-gateway/${gatewayId}`, payload)
    .then((response) => response.data.data);
}

export function listDeviceGatewayEvents(gatewayCode?: string, pageSize = 20) {
  return request
    .get<ApiResponse<DeviceGatewayEventItem[]>>("/device-gateway/events", {
      params: { gatewayCode, pageSize },
    })
    .then((response) => response.data.data);
}

export function discoverDeviceGateway(gatewayCode: string) {
  return request
    .post<ApiResponse<DeviceGatewayDiscoverResult>>(`/device-gateway/${gatewayCode}/discover`)
    .then((response) => response.data.data);
}

export function syncDeviceGateway(gatewayCode: string) {
  return request
    .post<ApiResponse<DeviceGatewaySyncResult>>(`/device-gateway/${gatewayCode}/sync`)
    .then((response) => response.data.data);
}

export function listDeviceModels(params: DeviceModelListParams) {
  return request
    .get<ApiResponse<PaginatedList<DeviceModelItem>>>("/device-models", { params })
    .then((response) => response.data.data);
}

export function createDeviceModel(payload: DeviceModelPayload) {
  return request
    .post<ApiResponse<DeviceModelItem>>("/device-models", payload)
    .then((response) => response.data.data);
}

export function updateDeviceModel(modelId: number, payload: DeviceModelPayload) {
  return request
    .put<ApiResponse<DeviceModelItem>>(`/device-models/${modelId}`, payload)
    .then((response) => response.data.data);
}

export function deleteDeviceModel(modelId: number) {
  return request.delete<ApiResponse<undefined>>(`/device-models/${modelId}`);
}
