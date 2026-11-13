import axios from "axios";

import { attachAuthenticatedInterceptors } from "./request";

export interface GoviewResponse<T> {
  code: number;
  data: T;
  message: string;
}

export const goviewRequest = axios.create({
  baseURL: "/api/goview",
  timeout: 15000,
});

attachAuthenticatedInterceptors(goviewRequest, {
  isUnauthorizedResponse: (response) => {
    const payload = response.data as Partial<GoviewResponse<unknown>> | undefined;
    return payload?.code === 401;
  },
});
