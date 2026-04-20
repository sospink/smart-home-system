import { request } from "../lib/request";
import type {
  ApiResponse,
  CreateUserPayload,
  PaginatedList,
  ResetUserPasswordPayload,
  UserListParams,
  UserListItem,
} from "../types/api";

export function listUsers(params: UserListParams) {
  return request
    .get<ApiResponse<PaginatedList<UserListItem>>>("/users", { params })
    .then((response) => response.data.data);
}

export function createUser(payload: CreateUserPayload) {
  return request
    .post<ApiResponse<UserListItem>>("/users", payload)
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
