import { request } from "../lib/request";
import type {
  ApiResponse,
  DeviceAccessPolicyItem,
  DeviceAccessPolicyListParams,
  DeviceAccessPolicyListResult,
  DeviceAccessPolicyPayload,
} from "../types/api";

export function listDeviceAccessPolicies(params: DeviceAccessPolicyListParams) {
  return request
    .get<
      ApiResponse<DeviceAccessPolicyListResult>
    >("/device-access/policies", { params })
    .then((response) => response.data.data);
}

export function createDeviceAccessPolicy(payload: DeviceAccessPolicyPayload) {
  return request
    .post<
      ApiResponse<DeviceAccessPolicyItem>
    >("/device-access/policies", payload)
    .then((response) => response.data.data);
}

export function updateDeviceAccessPolicy(
  policyId: number,
  payload: DeviceAccessPolicyPayload,
) {
  return request
    .put<
      ApiResponse<DeviceAccessPolicyItem>
    >(`/device-access/policies/${policyId}`, payload)
    .then((response) => response.data.data);
}

export function deleteDeviceAccessPolicy(policyId: number) {
  return request.delete<ApiResponse<undefined>>(
    `/device-access/policies/${policyId}`,
  );
}
