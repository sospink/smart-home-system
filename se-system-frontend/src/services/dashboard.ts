import { request } from "../lib/request";
import type { ApiResponse, DashboardSummary } from "../types/api";

export function getDashboardSummary() {
  return request
    .get<ApiResponse<DashboardSummary>>("/dashboard/summary")
    .then((response) => response.data.data);
}
