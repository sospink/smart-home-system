import { request } from "../lib/request";
import type {
  ApiResponse,
  BatchImportUsersPayload,
  BatchImportUsersResult,
  CreateUserPayload,
  ResetUserPasswordPayload,
  UserListParams,
  UserListItem,
  UserListResult,
} from "../types/api";

export function listUsers(params: UserListParams) {
  return request
    .get<ApiResponse<UserListResult>>("/users", { params })
    .then((response) => response.data.data);
}

export function createUser(payload: CreateUserPayload) {
  return request
    .post<ApiResponse<UserListItem>>("/users", payload)
    .then((response) => response.data.data);
}

export function importUsers(payload: BatchImportUsersPayload) {
  return request
    .post<ApiResponse<BatchImportUsersResult>>("/users/import", payload)
    .then((response) => response.data.data);
}

export function updateUserStatus(
  userId: number,
  status: "active" | "disabled",
) {
  return request
    .patch<ApiResponse<UserListItem>>(`/users/${userId}/status`, { status })
    .then((response) => response.data.data);
}

export function deleteUser(userId: number) {
  return request.delete<ApiResponse<undefined>>(`/users/${userId}`);
}

export function resetUserPassword(
  userId: number,
  payload: ResetUserPasswordPayload,
) {
  return request.post<ApiResponse<undefined>>(
    `/users/${userId}/reset-password`,
    payload,
  );
}
