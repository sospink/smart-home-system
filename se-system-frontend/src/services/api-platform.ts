import { request } from "../lib/request";
import type {
  ApiResponse,
  APIDebuggerExecuteRequest,
  APIDebuggerExecuteResult,
  APIMQTTDebugSession,
  APIPlatformDocumentation,
  APIMQTTDocument,
  APIWebSocketDebugSession,
  APIPlatformOverview,
  APIRESTCatalog,
  APIWebSocketDocument,
} from "../types/api";

export function getAPIPlatformOverview() {
  return request
    .get<ApiResponse<APIPlatformOverview>>("/api-platform/overview")
    .then((response) => response.data.data);
}

export function getAPIRESTCatalog() {
  return request
    .get<ApiResponse<APIRESTCatalog>>("/api-platform/rest")
    .then((response) => response.data.data);
}

export function getAPIWebSocketDocument() {
  return request
    .get<ApiResponse<APIWebSocketDocument>>("/api-platform/websocket")
    .then((response) => response.data.data);
}

export function getAPIMQTTDocument() {
  return request
    .get<ApiResponse<APIMQTTDocument>>("/api-platform/mqtt")
    .then((response) => response.data.data);
}

export function getAPIPlatformDocumentation() {
  return request
    .get<ApiResponse<APIPlatformDocumentation>>("/api-platform/docs")
    .then((response) => response.data.data);
}

export function exportAPIPlatformCatalog(format: "json" | "csv") {
  return request.get<Blob>("/api-platform/catalog/export", {
    params: { format },
    responseType: "blob",
  });
}

export function executeAPIDebugger(payload: APIDebuggerExecuteRequest) {
  return request
    .post<ApiResponse<APIDebuggerExecuteResult>>("/api-platform/debugger/execute", payload)
    .then((response) => response.data.data);
}

export function openAPIWebSocketSession(payload: { entry_id: string; action?: string }) {
  return request
    .post<ApiResponse<APIWebSocketDebugSession>>("/api-platform/websocket/session", payload)
    .then((response) => response.data.data);
}

export function executeAPIMQTTSession(payload: { entry_id: string; action?: string; payload?: string }) {
  return request
    .post<ApiResponse<APIMQTTDebugSession>>("/api-platform/mqtt/session", payload)
    .then((response) => response.data.data);
}
