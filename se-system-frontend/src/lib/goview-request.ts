import axios from "axios";

import { useAuthStore } from "../stores/auth-store";

export interface GoviewResponse<T> {
  code: number;
  data: T;
  message: string;
}

export const goviewRequest = axios.create({
  baseURL: "/api/goview",
  timeout: 15000,
});

goviewRequest.interceptors.request.use((config) => {
  const { accessToken, user } = useAuthStore.getState();

  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`;
  }

  if (user?.tenant_code) {
    config.headers["X-Workspace-ID"] = user.tenant_code;
  }

  return config;
});

goviewRequest.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().clearSession();
      if (window.location.pathname !== "/login") {
        window.location.href = "/login";
      }
    }

    return Promise.reject(error);
  },
);
