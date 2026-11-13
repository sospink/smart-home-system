import axios from "axios";

import { attachAuthenticatedInterceptors } from "../lib/request";
import type { AmisProjectPageResult, AmisSSOTicketResult, ApiResponse } from "../types/api";

const amisRequest = axios.create({
  baseURL: "/api/amis",
  timeout: 15000,
  withCredentials: true,
});

attachAuthenticatedInterceptors(amisRequest);

export function createAmisSSOTicket() {
  return amisRequest
    .post<ApiResponse<AmisSSOTicketResult>>("/sys/sso-ticket")
    .then((response) => response.data.data);
}

export function getAmisProjectPage(projectId: number) {
  return amisRequest
    .get<ApiResponse<AmisProjectPageResult>>("/project/page", {
      params: { projectId },
    })
    .then((response) => response.data.data);
}

export function saveAmisProjectPage(projectId: number, schemaJSON: string) {
  return amisRequest
    .post<ApiResponse<AmisProjectPageResult>>("/project/page/save", {
      project_id: projectId,
      schema_json: schemaJSON,
    })
    .then((response) => response.data.data);
}

export function resetAmisProjectPage(projectId: number) {
  return amisRequest
    .post<ApiResponse<AmisProjectPageResult>>("/project/page/reset", {
      project_id: projectId,
    })
    .then((response) => response.data.data);
}
