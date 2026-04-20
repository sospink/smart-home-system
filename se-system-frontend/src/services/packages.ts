import { request } from "../lib/request";
import type {
  ApiResponse,
  AppPackageItem,
  AppPackageListParams,
  AppPackagePayload,
  PaginatedList,
} from "../types/api";

export function listPackages(params: AppPackageListParams) {
  return request
    .get<ApiResponse<PaginatedList<AppPackageItem>>>("/packages", { params })
    .then((response) => response.data.data);
}

export function createPackage(payload: AppPackagePayload) {
  return request
    .post<ApiResponse<AppPackageItem>>("/packages", payload)
    .then((response) => response.data.data);
}

export function downloadPackage(packageCode: string) {
  return request.get(`/packages/${packageCode}/download`, {
    responseType: "blob",
  });
}
