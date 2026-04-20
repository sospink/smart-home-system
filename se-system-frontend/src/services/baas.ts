import { request } from "../lib/request";
import type {
  ApiResponse,
  BaaSCollectionItem,
  BaaSCollectionListParams,
  BaaSCollectionPayload,
  BaaSDeployProfilesResult,
  BaaSFunctionItem,
  BaaSFunctionListParams,
  BaaSFunctionPayload,
  BaaSFunctionRunPayload,
  BaaSFunctionRunResult,
  BaaSObjectFileItem,
  BaaSObjectFileListParams,
  BaaSScheduledTaskItem,
  BaaSScheduledTaskListParams,
  BaaSScheduledTaskPayload,
  BaaSSummaryResponse,
  BaaSRecordItem,
  BaaSRecordListParams,
  BaaSRecordPayload,
  BaaSUploadFilePayload,
  PaginatedList,
} from "../types/api";

export interface BaaSCollectionListResponse extends PaginatedList<BaaSCollectionItem> {
  summary: BaaSSummaryResponse["database"];
}

export interface BaaSFunctionListResponse extends PaginatedList<BaaSFunctionItem> {
  summary: BaaSSummaryResponse["functions"];
}

export interface BaaSObjectFileListResponse extends PaginatedList<BaaSObjectFileItem> {
  summary: BaaSSummaryResponse["storage"];
}

export interface BaaSScheduledTaskListResponse extends PaginatedList<BaaSScheduledTaskItem> {
  summary: BaaSSummaryResponse["scheduler"];
}

export function getBaaSSummary() {
  return request
    .get<ApiResponse<BaaSSummaryResponse>>("/baas/summary")
    .then((response) => response.data.data);
}

export function listBaaSCollections(params: BaaSCollectionListParams) {
  return request
    .get<ApiResponse<BaaSCollectionListResponse>>("/baas/collections", { params })
    .then((response) => response.data.data);
}

export function listBaaSFunctions(params: BaaSFunctionListParams) {
  return request
    .get<ApiResponse<BaaSFunctionListResponse>>("/baas/functions", { params })
    .then((response) => response.data.data);
}

export function createBaaSFunction(payload: BaaSFunctionPayload) {
  return request
    .post<ApiResponse<BaaSFunctionItem>>("/baas/functions", payload)
    .then((response) => response.data.data);
}

export function updateBaaSFunction(functionId: number, payload: BaaSFunctionPayload) {
  return request
    .put<ApiResponse<BaaSFunctionItem>>(`/baas/functions/${functionId}`, payload)
    .then((response) => response.data.data);
}

export function deleteBaaSFunction(functionId: number) {
  return request.delete<ApiResponse<undefined>>(`/baas/functions/${functionId}`);
}

export function runBaaSFunction(functionId: number, payload: BaaSFunctionRunPayload) {
  return request
    .post<ApiResponse<BaaSFunctionRunResult>>(`/baas/functions/${functionId}/run`, payload)
    .then((response) => response.data.data);
}

export function getBaaSDeployProfiles() {
  return request
    .get<ApiResponse<BaaSDeployProfilesResult>>("/baas/deploy/profiles")
    .then((response) => response.data.data);
}

export function exportBaaSDeployProfile(target: "local" | "cloud", type: "compose" | "env") {
  return request.get("/baas/deploy/export", {
    params: { target, type },
    responseType: "blob",
  });
}

export function createBaaSCollection(payload: BaaSCollectionPayload) {
  return request
    .post<ApiResponse<BaaSCollectionItem>>("/baas/collections", payload)
    .then((response) => response.data.data);
}

export function updateBaaSCollection(collectionId: number, payload: BaaSCollectionPayload) {
  return request
    .put<ApiResponse<BaaSCollectionItem>>(`/baas/collections/${collectionId}`, payload)
    .then((response) => response.data.data);
}

export function deleteBaaSCollection(collectionId: number) {
  return request.delete<ApiResponse<undefined>>(`/baas/collections/${collectionId}`);
}

export function listBaaSRecords(params: BaaSRecordListParams) {
  return request
    .get<ApiResponse<PaginatedList<BaaSRecordItem>>>("/baas/records", { params })
    .then((response) => response.data.data);
}

export function createBaaSRecord(payload: BaaSRecordPayload) {
  return request
    .post<ApiResponse<BaaSRecordItem>>("/baas/records", payload)
    .then((response) => response.data.data);
}

export function updateBaaSRecord(recordId: number, payload: BaaSRecordPayload) {
  return request
    .put<ApiResponse<BaaSRecordItem>>(`/baas/records/${recordId}`, payload)
    .then((response) => response.data.data);
}

export function deleteBaaSRecord(recordId: number, collectionId: number) {
  return request.delete<ApiResponse<undefined>>(`/baas/records/${recordId}`, {
    params: { collectionId },
  });
}

export function listBaaSFiles(params: BaaSObjectFileListParams) {
  return request
    .get<ApiResponse<BaaSObjectFileListResponse>>("/baas/storage/files", { params })
    .then((response) => response.data.data);
}

export function uploadBaaSFile(payload: BaaSUploadFilePayload) {
  const formData = new FormData();
  formData.append("file", payload.file);
  if (payload.bucket_name) {
    formData.append("bucket_name", payload.bucket_name);
  }
  if (payload.category) {
    formData.append("category", payload.category);
  }
  if (payload.uploaded_by) {
    formData.append("uploaded_by", payload.uploaded_by);
  }

  return request
    .post<ApiResponse<BaaSObjectFileItem>>("/baas/storage/files/upload", formData, {
      headers: {
        "Content-Type": "multipart/form-data",
      },
    })
    .then((response) => response.data.data);
}

export function downloadBaaSFile(fileId: number) {
  return request.get(`/baas/storage/files/${fileId}/download`, {
    responseType: "blob",
  });
}

export function deleteBaaSFile(fileId: number) {
  return request.delete<ApiResponse<undefined>>(`/baas/storage/files/${fileId}`);
}

export function listBaaSTasks(params: BaaSScheduledTaskListParams) {
  return request
    .get<ApiResponse<BaaSScheduledTaskListResponse>>("/baas/scheduler/tasks", { params })
    .then((response) => response.data.data);
}

export function createBaaSTask(payload: BaaSScheduledTaskPayload) {
  return request
    .post<ApiResponse<BaaSScheduledTaskItem>>("/baas/scheduler/tasks", payload)
    .then((response) => response.data.data);
}

export function updateBaaSTask(taskId: number, payload: BaaSScheduledTaskPayload) {
  return request
    .put<ApiResponse<BaaSScheduledTaskItem>>(`/baas/scheduler/tasks/${taskId}`, payload)
    .then((response) => response.data.data);
}

export function deleteBaaSTask(taskId: number) {
  return request.delete<ApiResponse<undefined>>(`/baas/scheduler/tasks/${taskId}`);
}

export function runBaaSTaskNow(taskId: number) {
  return request
    .post<ApiResponse<BaaSScheduledTaskItem>>(`/baas/scheduler/tasks/${taskId}/run`)
    .then((response) => response.data.data);
}
