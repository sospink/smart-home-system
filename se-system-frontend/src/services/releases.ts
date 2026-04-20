import { request } from "../lib/request";
import type {
  ApiResponse,
  AppReleaseItem,
  AppReleaseListParams,
  AppReleasePayload,
  PaginatedList,
} from "../types/api";

export function listReleases(params: AppReleaseListParams) {
  return request
    .get<ApiResponse<PaginatedList<AppReleaseItem>>>("/releases", { params })
    .then((response) => response.data.data);
}

export function createRelease(payload: AppReleasePayload) {
  return request
    .post<ApiResponse<AppReleaseItem>>("/releases", payload)
    .then((response) => response.data.data);
}
