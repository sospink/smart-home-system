import { request } from "../lib/request";
import type { ApiResponse, PaginatedList } from "../types/api";

export interface SceneAction {
  device_key: string;
  command: "turn_on" | "turn_off";
}

export interface SceneActionResult extends SceneAction {
  status: "success" | "failed";
  message: string;
}

export interface SceneItem {
  id: number;
  tenant_code: string;
  name: string;
  scene_code: string;
  status: "enabled" | "disabled";
  trigger_type: "manual" | "schedule" | "device-event";
  trigger_summary: string;
  action_summary: string;
  device_scope: string;
  actions: SceneAction[] | null;
  last_result: string;
  last_executed_at?: string | null;
  execute_count: number;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface ScenePayload {
  name: string;
  scene_code: string;
  status: SceneItem["status"];
  trigger_type: SceneItem["trigger_type"];
  trigger_summary?: string;
  action_summary: string;
  device_scope?: string;
  actions: SceneAction[];
  created_by?: string;
}

export interface SceneExecutionItem {
  id: number;
  tenant_code: string;
  scene_id: number;
  scene_code: string;
  trigger_source: string;
  result_status: "pending" | "success" | "failed";
  result_message: string;
  action_results: SceneActionResult[] | null;
  executed_by: string;
  duration_ms: number;
  created_at: string;
}

export interface SceneExecuteResult {
  scene: SceneItem;
  execution: SceneExecutionItem;
  action_results: SceneActionResult[];
  message: string;
}

export interface SceneListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: string;
  triggerType?: string;
}

export function listScenes(params: SceneListParams = {}) {
  return request
    .get<ApiResponse<PaginatedList<SceneItem>>>("/scenes", { params })
    .then((response) => response.data.data);
}

export function createScene(payload: ScenePayload) {
  return request
    .post<ApiResponse<SceneItem>>("/scenes", payload)
    .then((response) => response.data.data);
}

export function updateScene(sceneId: number, payload: ScenePayload) {
  return request
    .put<ApiResponse<SceneItem>>(`/scenes/${sceneId}`, payload)
    .then((response) => response.data.data);
}

export function deleteScene(sceneId: number) {
  return request.delete<ApiResponse<undefined>>(`/scenes/${sceneId}`);
}

export function executeScene(sceneId: number, executedBy?: string) {
  return request
    .post<ApiResponse<SceneExecuteResult>>(`/scenes/${sceneId}/execute`, {
      trigger_source: "management-console",
      executed_by: executedBy,
    })
    .then((response) => response.data.data);
}

export function listSceneExecutions(sceneId: number, params: { page?: number; pageSize?: number } = {}) {
  return request
    .get<ApiResponse<PaginatedList<SceneExecutionItem>>>(`/scenes/${sceneId}/executions`, { params })
    .then((response) => response.data.data);
}
