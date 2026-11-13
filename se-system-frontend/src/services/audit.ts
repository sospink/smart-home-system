import { request } from "../lib/request";
import type { ApiResponse, AuditLogListParams, AuditLogListResult } from "../types/api";

export function listAuditLogs(params: AuditLogListParams) {
  return request
    .get<ApiResponse<AuditLogListResult>>("/audit/logs", { params })
    .then((response) => response.data.data);
}
