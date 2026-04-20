import { request } from "../lib/request";
import type {
  ApiResponse,
  DeviceGatewayOverview,
  DeviceGatewayPayload,
  DeviceModelItem,
  DeviceModelListParams,
  DeviceModelPayload,
  PaginatedList,
} from "../types/api";

export function getDeviceGatewayOverview() {
  return request
    .get<ApiResponse<DeviceGatewayOverview>>("/device-gateway/overview")
    .then((response) => response.data.data);
}

export function updateDeviceGateway(gatewayId: number, payload: DeviceGatewayPayload) {
  return request
    .put<ApiResponse<DeviceGatewayOverview>>(`/device-gateway/${gatewayId}`, payload)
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
