import { request } from "../lib/request";
import type {
  ApiResponse,
  DataAnalyticsResult,
  DataCollectionLogItem,
  DataCollectionLogListParams,
  DataCollectionRuleItem,
  DataCollectionRuleListParams,
  DataCollectionRuleListResponse,
  DataCollectionRulePayload,
  DataCollectionRunResult,
  DataFilterOptionsResult,
  DataQueryItem,
  DataQueryParams,
  DataTimeseriesOverview,
  PaginatedList,
  VisualizationCatalog,
} from "../types/api";

export function getDataCollectionSummary() {
  return request
    .get<ApiResponse<DataCollectionRuleListResponse["summary"]>>("/data/collection/summary")
    .then((response) => response.data.data);
}

export function listDataCollectionRules(params: DataCollectionRuleListParams) {
  return request
    .get<ApiResponse<DataCollectionRuleListResponse>>("/data/collection/rules", { params })
    .then((response) => response.data.data);
}

export function createDataCollectionRule(payload: DataCollectionRulePayload) {
  return request
    .post<ApiResponse<DataCollectionRuleItem>>("/data/collection/rules", payload)
    .then((response) => response.data.data);
}

export function updateDataCollectionRule(ruleId: number, payload: DataCollectionRulePayload) {
  return request
    .put<ApiResponse<DataCollectionRuleItem>>(`/data/collection/rules/${ruleId}`, payload)
    .then((response) => response.data.data);
}

export function runDataCollectionRule(ruleId: number) {
  return request
    .post<ApiResponse<DataCollectionRunResult>>(`/data/collection/rules/${ruleId}/run`)
    .then((response) => response.data.data);
}

export function deleteDataCollectionRule(ruleId: number) {
  return request.delete<ApiResponse<undefined>>(`/data/collection/rules/${ruleId}`);
}

export function listDataCollectionLogs(params: DataCollectionLogListParams) {
  return request
    .get<ApiResponse<PaginatedList<DataCollectionLogItem>>>("/data/collection/logs", { params })
    .then((response) => response.data.data);
}

export function getDataTimeseriesOverview(sourceScope: DataQueryParams["sourceScope"] = "real") {
  return request
    .get<ApiResponse<DataTimeseriesOverview>>("/data/timeseries/overview", { params: { sourceScope } })
    .then((response) => response.data.data);
}

export function queryData(params: DataQueryParams) {
  return request
    .get<ApiResponse<PaginatedList<DataQueryItem>>>("/data/query", { params })
    .then((response) => response.data.data);
}

export function getDataFilterOptions(sourceScope: DataQueryParams["sourceScope"] = "real") {
  return request
    .get<ApiResponse<DataFilterOptionsResult>>("/data/filter-options", { params: { sourceScope } })
    .then((response) => response.data.data);
}

export function getDataAnalytics(params: Omit<DataQueryParams, "page" | "pageSize">) {
  return request
    .get<ApiResponse<DataAnalyticsResult>>("/data/analytics", { params })
    .then((response) => response.data.data);
}

export function getVisualizationCatalog() {
  return request
    .get<ApiResponse<VisualizationCatalog>>("/data/visualization")
    .then((response) => response.data.data);
}

export function exportData(params: DataQueryParams & { format: "csv" | "xlsx" | "json" }) {
  return request.get("/data/export", {
    params,
    responseType: "blob",
  });
}
