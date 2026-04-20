import { request } from "../lib/request";
import type {
  ApiResponse,
  AppProjectVersionCompareResult,
  AppProjectVersionItem,
  AppProjectVersionListParams,
  AppProjectVersionPayload,
  PaginatedList,
} from "../types/api";

export function listProjectVersions(
  projectId: number,
  params: AppProjectVersionListParams,
) {
  return request
    .get<ApiResponse<PaginatedList<AppProjectVersionItem>>>(
      `/projects/${projectId}/versions`,
      { params },
    )
    .then((response) => response.data.data);
}

export function createProjectVersion(
  projectId: number,
  payload: AppProjectVersionPayload,
) {
  return request
    .post<ApiResponse<AppProjectVersionItem>>(`/projects/${projectId}/versions`, payload)
    .then((response) => response.data.data);
}

export function compareProjectVersions(
  projectId: number,
  leftVersionId: number,
  rightVersionId: number,
) {
  return request
    .get<ApiResponse<AppProjectVersionCompareResult>>(
      `/projects/${projectId}/versions/compare`,
      {
        params: {
          leftVersionId,
          rightVersionId,
        },
      },
    )
    .then((response) => response.data.data);
}

export function rollbackProjectVersion(projectId: number, versionId: number) {
  return request
    .post<ApiResponse<AppProjectVersionItem>>(
      `/projects/${projectId}/versions/${versionId}/rollback`,
    )
    .then((response) => response.data.data);
}
