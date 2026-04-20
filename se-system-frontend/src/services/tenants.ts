import { request } from "../lib/request";
import type {
  ApiResponse,
  PaginatedList,
  SwitchTenantResponse,
  TenantItem,
  TenantListParams,
  TenantPayload,
} from "../types/api";

export function listTenants(params: TenantListParams) {
  return request
    .get<ApiResponse<PaginatedList<TenantItem>>>("/tenants", { params })
    .then((response) => response.data.data);
}

export function createTenant(payload: TenantPayload) {
  return request
    .post<ApiResponse<TenantItem>>("/tenants", payload)
    .then((response) => response.data.data);
}

export function updateTenant(tenantId: number, payload: TenantPayload) {
  return request
    .put<ApiResponse<TenantItem>>(`/tenants/${tenantId}`, payload)
    .then((response) => response.data.data);
}

export function switchTenant(tenantId: number) {
  return request
    .post<ApiResponse<SwitchTenantResponse>>(`/tenants/${tenantId}/switch`)
    .then((response) => response.data.data);
}
