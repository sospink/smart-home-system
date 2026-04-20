import { request } from "../lib/request";
import type { ApiResponse, AuditLogItem } from "../types/api";

export function listAuditLogs() {
  return request
    .get<ApiResponse<AuditLogItem[]>>("/audit/logs")
    .then((response) => response.data.data);
}
