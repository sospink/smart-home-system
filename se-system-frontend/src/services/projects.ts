import { request } from "../lib/request";
import type {
  ApiResponse,
  AppProjectItem,
  AppProjectListParams,
  AppProjectPayload,
  ImportProjectsPayload,
  ImportProjectsResult,
  PaginatedList,
} from "../types/api";

export const projectOptionsStaleTime = 30_000;

export function getProjectOptionsQueryKey(tenantCode?: string | null) {
  return ["project-options", tenantCode ?? ""] as const;
}

export function listProjects(params: AppProjectListParams) {
  return request
    .get<ApiResponse<PaginatedList<AppProjectItem>>>("/projects", { params })
    .then((response) => response.data.data);
}

export function createProject(payload: AppProjectPayload) {
  return request
    .post<ApiResponse<AppProjectItem>>("/projects", payload)
    .then((response) => response.data.data);
}

export function updateProject(projectId: number, payload: AppProjectPayload) {
  return request
    .put<ApiResponse<AppProjectItem>>(`/projects/${projectId}`, payload)
    .then((response) => response.data.data);
}

export function deleteProject(projectId: number) {
  return request.delete<ApiResponse<undefined>>(`/projects/${projectId}`);
}

export function importProjects(payload: ImportProjectsPayload) {
  return request
    .post<ApiResponse<ImportProjectsResult>>("/projects/import", payload)
    .then((response) => response.data.data);
}

export function exportProject(projectId: number) {
  return request.get(`/projects/${projectId}/export`, {
    responseType: "blob",
  });
}
