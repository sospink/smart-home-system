import { request } from "../lib/request";
import type {
  ApiResponse,
  TemplateDetail,
  TemplateImportPayload,
  TemplateImportResult,
  TemplateListParams,
  TemplateListResult,
  TemplateScaffoldPayload,
} from "../types/api";

export function listTemplates(params: TemplateListParams) {
  return request
    .get<ApiResponse<TemplateListResult>>("/templates", { params })
    .then((response) => response.data.data);
}

export function getTemplateDetail(templateCode: string) {
  return request
    .get<ApiResponse<TemplateDetail>>(`/templates/${templateCode}`)
    .then((response) => response.data.data);
}

export function importTemplate(templateCode: string, payload: TemplateImportPayload) {
  return request
    .post<ApiResponse<TemplateImportResult>>(`/templates/${templateCode}/import`, payload)
    .then((response) => response.data.data);
}

export function listTemplateScaffoldOptions() {
  return request
    .get<ApiResponse<TemplateListResult>>("/templates/scaffold/options")
    .then((response) => response.data.data);
}

export function generateTemplateScaffold(payload: TemplateScaffoldPayload) {
  return request.post("/templates/scaffold/generate", payload, {
    responseType: "blob",
  });
}
