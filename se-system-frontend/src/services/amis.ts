import axios from "axios";

import { useAuthStore } from "../stores/auth-store";
import type { AmisProjectPageResult, AmisSSOTicketResult, ApiResponse } from "../types/api";

const amisRequest = axios.create({
  baseURL: "/api/amis",
  timeout: 15000,
  withCredentials: true,
});

amisRequest.interceptors.request.use((config) => {
  const { accessToken, user } = useAuthStore.getState();

  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`;
  }

  if (user?.tenant_code) {
    config.headers["X-Workspace-ID"] = user.tenant_code;
  }

  return config;
});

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

export function resetAmisProjectPage(projectId: number) {
  return amisRequest
    .post<ApiResponse<AmisProjectPageResult>>("/project/page/reset", {
      project_id: projectId,
    })
    .then((response) => response.data.data);
}
