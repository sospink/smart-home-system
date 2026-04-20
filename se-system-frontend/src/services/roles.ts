import { request } from "../lib/request";
import type {
  ApiResponse,
  PaginatedList,
  RoleItem,
  RoleListParams,
  RolePayload,
} from "../types/api";

export function listRoles(params: RoleListParams) {
  return request
    .get<ApiResponse<PaginatedList<RoleItem>>>("/roles", { params })
    .then((response) => response.data.data);
}

export function createRole(payload: RolePayload) {
  return request
    .post<ApiResponse<RoleItem>>("/roles", payload)
    .then((response) => response.data.data);
}

export function updateRole(roleId: number, payload: RolePayload) {
  return request
    .put<ApiResponse<RoleItem>>(`/roles/${roleId}`, payload)
    .then((response) => response.data.data);
}
