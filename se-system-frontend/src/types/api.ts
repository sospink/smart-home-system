export interface ApiResponse<T> {
  message: string;
  data: T;
}

export interface PaginatedList<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
}

export interface AuthUser {
  id: number;
  username: string;
  display_name: string;
  role_code: string;
  status: string;
  tenant_code: string;
  workspace_name: string;
  permission_codes: string[];
}

export interface LoginResponse {
  token: TokenPair;
  user: AuthUser;
}

export interface UserListItem {
  id: number;
  username: string;
  display_name: string;
  email: string;
  role_code: string;
  tenant_code: string;
  status: "active" | "disabled";
  created_at: string;
  updated_at: string;
}

export interface CreateUserPayload {
  username: string;
  display_name: string;
  email?: string;
  password: string;
  role_code: string;
}

export interface DeviceItem {
  id: number;
  name: string;
  product_key: string;
  category: string;
  tenant_code: string;
  group_name: string;
  tags: string;
  status: "online" | "offline" | "disabled";
  description: string;
  created_at: string;
  updated_at: string;
}

export interface ResetUserPasswordPayload {
  new_password: string;
}

export interface DeviceStatusSnapshot {
  id: number;
  name: string;
  product_key: string;
  category: string;
  group_name: string;
  status: DeviceItem["status"];
  reported_at: string;
  signal_level: number;
}

export interface DeviceStatusMessage {
  type: "device_status_snapshot";
  timestamp: string;
  data: DeviceStatusSnapshot[];
  summary: {
    online_count: number;
    offline_count: number;
    disabled_count: number;
  };
}

export interface DevicePayload {
  name: string;
  product_key: string;
  category: string;
  group_name?: string;
  tags?: string;
  status?: DeviceItem["status"];
  description?: string;
}

export type DeviceControlCommand =
  | "turn_on"
  | "turn_off"
  | "disable"
  | "enable"
  | "reboot";

export interface DeviceControlPayload {
  command: DeviceControlCommand;
}

export interface DeviceControlResult {
  device: DeviceItem;
  command: DeviceControlCommand;
  command_label: string;
  result_message: string;
}

export interface DeviceGatewayItem {
  id: number;
  tenant_code: string;
  name: string;
  gateway_code: string;
  status: "active" | "inactive" | "maintenance";
  host: string;
  port: number;
  protocol_summary: string;
  description: string;
  last_heartbeat_at: string;
  online_device_count: number;
  total_device_count: number;
}

export interface DeviceProtocolItem {
  code: string;
  name: string;
  status: "ready" | "standby" | "offline";
  version: string;
  default_port: number;
  connected_device_count: number;
  description: string;
}

export interface DeviceGatewayOverview {
  gateway: DeviceGatewayItem;
  protocols: DeviceProtocolItem[];
}

export interface DeviceGatewayPayload {
  name: string;
  status?: DeviceGatewayItem["status"];
  host: string;
  port?: number;
  description?: string;
}

export interface DeviceModelItem {
  id: number;
  tenant_code: string;
  name: string;
  model_code: string;
  category: string;
  property_codes: string[];
  function_codes: string[];
  event_codes: string[];
  description: string;
  bound_device_count: number;
  created_at: string;
  updated_at: string;
}

export interface DeviceModelListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  category?: string;
}

export interface DeviceModelPayload {
  name: string;
  model_code: string;
  category: string;
  property_codes?: string[];
  function_codes?: string[];
  event_codes?: string[];
  description?: string;
}

export interface AuditLogItem {
  id: number;
  user_id: number;
  username: string;
  role_code: string;
  action: string;
  resource: string;
  method: string;
  path: string;
  status_code: number;
  client_ip: string;
  user_agent: string;
  detail: string;
  created_at: string;
}

export interface UserListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  roleCode?: string;
  status?: string;
  tenantCode?: string;
}

export interface RoleItem {
  id: number;
  tenant_code: string;
  code: string;
  name: string;
  description: string;
  permission_codes: string[];
  permission_count: number;
  created_at: string;
  updated_at: string;
}

export interface RoleListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
}

export interface RolePayload {
  code: string;
  name: string;
  description?: string;
  permission_codes?: string[];
}

export interface TenantItem {
  id: number;
  tenant_code: string;
  name: string;
  workspace_name: string;
  status: "active" | "disabled";
  owner_name: string;
  member_count: number;
  project_count: number;
  description: string;
  is_current: boolean;
  created_at: string;
  updated_at: string;
}

export interface TenantListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: string;
}

export interface TenantPayload {
  tenant_code: string;
  name: string;
  workspace_name: string;
  status?: "active" | "disabled";
  owner_name?: string;
  member_count?: number;
  project_count?: number;
  description?: string;
}

export interface DeviceListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: string;
  category?: string;
  tenantCode?: string;
}

export interface DeviceAccessPolicyItem {
  id: number;
  tenant_code: string;
  tenant_name: string;
  target_type: "user" | "project";
  target_id: number;
  target_code: string;
  target_name: string;
  access_level: "view" | "control" | "manage";
  device_ids: number[];
  device_names: string[];
  device_count: number;
  description: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface DeviceAccessPolicyListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  tenantCode?: string;
  targetType?: "user" | "project" | "";
}

export interface DeviceAccessPolicyPayload {
  tenant_code?: string;
  target_type: "user" | "project";
  target_id: number;
  access_level: "view" | "control" | "manage";
  device_ids: number[];
  description?: string;
  created_by?: string;
}

export interface BaaSDatabaseSummary {
  collection_count: number;
  record_count: number;
  used_storage_bytes: number;
  database_capacity_gb: number;
}

export interface BaaSCollectionItem {
  id: number;
  name: string;
  collection_code: string;
  description: string;
  schema_json: string;
  record_count: number;
  storage_quota_gb: number;
  used_storage_bytes: number;
  created_at: string;
  updated_at: string;
}

export interface BaaSCollectionListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
}

export interface BaaSCollectionPayload {
  name: string;
  collection_code?: string;
  description?: string;
  schema_json: string;
  storage_quota_gb?: number;
}

export interface BaaSRecordItem {
  id: number;
  collection_id: number;
  record_key: string;
  title: string;
  payload_json: string;
  payload_size: number;
  created_at: string;
  updated_at: string;
}

export interface BaaSRecordListParams {
  collectionId: number;
  page?: number;
  pageSize?: number;
  keyword?: string;
}

export interface BaaSRecordPayload {
  collection_id: number;
  record_key?: string;
  title: string;
  payload_json: string;
}

export interface BaaSObjectStorageSummary {
  file_count: number;
  used_storage_bytes: number;
  object_storage_capacity_gb: number;
}

export interface BaaSObjectFileItem {
  id: number;
  bucket_name: string;
  file_name: string;
  stored_name: string;
  content_type: string;
  category: string;
  size_bytes: number;
  storage_path: string;
  uploaded_by: string;
  created_at: string;
  updated_at: string;
  download_url: string;
}

export interface BaaSObjectFileListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  category?: string;
  bucketName?: string;
}

export interface BaaSUploadFilePayload {
  bucket_name?: string;
  category?: string;
  uploaded_by?: string;
  file: File;
}

export interface BaaSSchedulerSummary {
  total_count: number;
  active_count: number;
  paused_count: number;
  minute_floor: number;
}

export interface BaaSFunctionSummary {
  total_count: number;
  active_count: number;
  node_function_count: number;
  python_function_count: number;
  max_timeout_seconds: number;
}

export interface BaaSDeploySummary {
  local_service_count: number;
  cloud_service_count: number;
  max_timeout_seconds: number;
  database_capacity_gb: number;
}

export interface BaaSFunctionItem {
  id: number;
  tenant_code: string;
  name: string;
  function_code: string;
  runtime: "nodejs" | "python";
  status: "active" | "disabled";
  trigger_type: "http" | "schedule" | "device-event";
  timeout_seconds: number;
  entry_handler: string;
  description: string;
  source_code: string;
  last_run_status: "idle" | "success" | "failed";
  last_run_duration_ms: number;
  last_run_log: string;
  last_run_output: string;
  last_run_at?: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface BaaSFunctionListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  runtime?: string;
  status?: string;
  triggerType?: string;
}

export interface BaaSFunctionPayload {
  name: string;
  function_code?: string;
  runtime: "nodejs" | "python";
  status?: "active" | "disabled";
  trigger_type: "http" | "schedule" | "device-event";
  timeout_seconds: number;
  entry_handler?: string;
  description?: string;
  source_code: string;
  created_by?: string;
}

export interface BaaSFunctionRunPayload {
  payload_json: string;
}

export interface BaaSFunctionRunResult {
  function: BaaSFunctionItem;
  output: string;
  log: string;
  duration_ms: number;
}

export interface BaaSDeployServiceItem {
  code: string;
  name: string;
  description: string;
  default_port: string;
}

export interface BaaSDeployEnvItem {
  key: string;
  example: string;
  description: string;
  required: boolean;
}

export interface BaaSDeployProfile {
  target: "local" | "cloud";
  name: string;
  description: string;
  start_command: string;
  compose_yaml: string;
  env_example: string;
  services: BaaSDeployServiceItem[];
  env_vars: BaaSDeployEnvItem[];
  steps: string[];
  database_capacity_gb: number;
  object_storage_capacity_gb: number;
  max_function_timeout_seconds: number;
}

export interface BaaSDeployProfilesResult {
  local: BaaSDeployProfile;
  cloud: BaaSDeployProfile;
}

export interface BaaSScheduledTaskItem {
  id: number;
  name: string;
  task_code: string;
  task_type: "device-control" | "data-collect" | "scene-trigger";
  status: "active" | "paused";
  interval_minutes: number;
  target_value: string;
  action_summary: string;
  last_result: string;
  run_count: number;
  created_by: string;
  last_run_at?: string | null;
  next_run_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface BaaSScheduledTaskListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  taskType?: string;
  status?: string;
}

export interface BaaSScheduledTaskPayload {
  name: string;
  task_code?: string;
  task_type: "device-control" | "data-collect" | "scene-trigger";
  status?: "active" | "paused";
  interval_minutes: number;
  target_value?: string;
  action_summary?: string;
  created_by?: string;
}

export interface BaaSSummaryResponse {
  database: BaaSDatabaseSummary;
  functions: BaaSFunctionSummary;
  storage: BaaSObjectStorageSummary;
  scheduler: BaaSSchedulerSummary;
  deploy: BaaSDeploySummary;
}

export interface APIPlatformOverview {
  rest_endpoint_count: number;
  rest_group_count: number;
  websocket_event_count: number;
  mqtt_topic_count: number;
  doc_section_count: number;
  debugger_path: string;
  api_base_url: string;
  websocket_url: string;
  mqtt_broker_url: string;
  available_count: number;
  planned_count: number;
  recent_debug_actions: APIDebugAction[];
}

export interface APIDebugAction {
  action: string;
  path: string;
  status_code: number;
  created_at: string;
}

export interface APIParameterField {
  name: string;
  label: string;
  in: string;
  type: string;
  required: boolean;
  description?: string;
  default_value?: string;
  options?: string[];
}

export interface APIRequestSchema {
  path_params: APIParameterField[];
  query_params: APIParameterField[];
  headers: APIParameterField[];
  body_fields: APIParameterField[];
  body_mode: string;
}

export interface APIRegistryEntry {
  id: string;
  name_zh: string;
  group: string;
  protocol: "REST" | "WebSocket" | "MQTT";
  method: string;
  path: string;
  channel: string;
  topic: string;
  auth_type: string;
  description: string;
  source_type: "platform" | "gateway" | "hardware" | "third-party";
  status: "available" | "planned";
  workspace_required: boolean;
  requires_hardware: boolean;
  requires_broker: boolean;
  tags: string[];
  contract_clauses: string[];
  request_schema: APIRequestSchema;
  response_schema?: unknown;
  sample_request: string;
  sample_response: string;
  broker_profile?: string;
  topic_template?: string;
  qos?: string;
  retain?: boolean;
}

export interface APIEndpointItem {
  id: string;
  group: string;
  name: string;
  method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  path: string;
  auth_type: string;
  status: string;
  description: string;
  request_example: string;
  response_example: string;
  tags: string[];
  source_type: string;
  workspace_required: boolean;
  requires_hardware: boolean;
  requires_broker: boolean;
  contract_clauses: string[];
  request_schema: APIRequestSchema;
}

export interface APIRESTCatalog {
  api_base_url: string;
  auth_header: string;
  groups: string[];
  items: APIEndpointItem[];
}

export interface APIRealtimeEvent {
  name: string;
  direction: string;
  description: string;
  payload_example: string;
}

export interface APIWebSocketChannel {
  entry: APIRegistryEntry;
  connection_url: string;
  heartbeat: string;
  auth_mode: string;
  event_structure: string[];
  events: APIRealtimeEvent[];
  connection_example: string;
}

export interface APIWebSocketDocument {
  connection_url: string;
  protocol: string;
  heartbeat: string;
  auth_mode: string;
  usage_steps: string[];
  events: APIRealtimeEvent[];
  connection_code: string;
  channels: APIWebSocketChannel[];
}

export interface APIMQTTTopic {
  id: string;
  topic: string;
  direction: string;
  qos: string;
  description: string;
  payload_example: string;
  status: "available" | "planned";
  source_type: string;
  requires_broker: boolean;
  requires_hardware: boolean;
  workspace_required: boolean;
  contract_clauses: string[];
  request_schema: APIRequestSchema;
}

export interface APIMQTTDocument {
  broker_url: string;
  client_pattern: string;
  auth_mode: string;
  usage_steps: string[];
  topics: APIMQTTTopic[];
  subscribe_code: string;
  publish_code: string;
  status_note: string;
}

export interface APIDocumentSection {
  key: string;
  title: string;
  summary: string;
  bullets: string[];
  code_example: string;
}

export interface APIErrorCode {
  code: string;
  meaning: string;
  handling_tip: string;
}

export interface APIPlatformDocumentation {
  api_base_url: string;
  auth_header: string;
  sections: APIDocumentSection[];
  error_codes: APIErrorCode[];
  quick_actions: string[];
  registry: APIRegistryEntry[];
}

export interface APIDebuggerExecuteRequest {
  entry_id: string;
  method?: string;
  path_params?: Record<string, string>;
  query_params?: Record<string, string>;
  headers?: Record<string, string>;
  body_text?: string;
}

export interface APIDebuggerExecuteResult {
  entry_id: string;
  name_zh: string;
  method: string;
  path: string;
  resolved_path: string;
  status_code: number;
  success: boolean;
  duration_ms: number;
  request_snapshot: Record<string, unknown>;
  response_headers: Record<string, string>;
  response_body: unknown;
  curl_command: string;
}

export interface APIWebSocketDebugSession {
  entry_id: string;
  name_zh: string;
  action: string;
  connection_url: string;
  heartbeat: string;
  auth_mode: string;
  event_structure: string[];
  events: APIRealtimeEvent[];
  message: string;
}

export interface APIMQTTSessionLog {
  timestamp: string;
  direction: string;
  topic: string;
  message: string;
  status: string;
}

export interface APIMQTTDebugSession {
  entry_id: string;
  name_zh: string;
  action: string;
  broker_profile: string;
  status_note: string;
  message: string;
  logs: APIMQTTSessionLog[];
}

export interface AppProjectItem {
  id: number;
  tenant_code: string;
  name: string;
  project_code: string;
  target_type: "Web" | "H5";
  status: "draft" | "published" | "archived";
  template_name: string;
  module_count: number;
  component_count: number;
  owner_name: string;
  description: string;
  entry_path: string;
  domain: string;
  latest_version: string;
  last_published_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface AppProjectLowCodePage {
  schema_json: string;
}

export interface AppProjectListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: string;
  category?: string;
  tenantCode?: string;
}

export interface AppProjectPayload {
  tenant_code?: string;
  name: string;
  project_code: string;
  target_type: "Web" | "H5";
  status?: "draft" | "published" | "archived";
  template_name?: string;
  module_count?: number;
  component_count?: number;
  owner_name?: string;
  description?: string;
  entry_path?: string;
  domain?: string;
  latest_version?: string;
}

export interface ImportProjectsPayload {
  projects: Array<AppProjectPayload & { low_code_page?: AppProjectLowCodePage }>;
}

export interface ImportProjectsResult {
  imported: number;
  items: AppProjectItem[];
}

export interface AmisSSOTicketResult {
  ticket: string;
  expiresIn: number;
}

export interface AmisProjectPageResult {
  project: AppProjectItem;
  schema_json: string;
  component_count: number;
  last_saved_at: string;
  has_custom_schema: boolean;
  editor_status: string;
}

export interface SwitchTenantResponse {
  tenant: TenantItem;
  user: AuthUser;
}

export interface TemplateModuleItem {
  name: string;
  description: string;
}

export interface TemplateAPIItem {
  name: string;
  method: string;
  path: string;
  description: string;
}

export interface TemplateScaffoldFile {
  path: string;
  description: string;
}

export interface TemplateListItem {
  code: string;
  name: string;
  category: string;
  summary: string;
  tags: string[];
  scenes: string[];
  modules: TemplateModuleItem[];
  target_types: Array<"Web" | "H5">;
  default_version: string;
}

export interface TemplateListParams {
  keyword?: string;
  category?: string;
}

export interface TemplateListResult {
  items: TemplateListItem[];
  total: number;
}

export interface TemplateDetail extends TemplateListItem {
  description: string;
  preview_highlights: string[];
  architecture: string[];
  api_references: TemplateAPIItem[];
  usage_guide: string[];
  import_guide: string[];
  scaffold_files: TemplateScaffoldFile[];
  recommended_modules: number;
  recommended_widgets: number;
}

export interface TemplateImportPayload {
  project_name?: string;
  project_code?: string;
  target_type?: "Web" | "H5";
  owner_name?: string;
  description?: string;
}

export interface TemplateImportResult {
  template: TemplateListItem;
  project: AppProjectItem;
  next_actions: string[];
}

export interface TemplateScaffoldPayload {
  template_code: string;
  project_name?: string;
  project_code?: string;
  target_type?: "Web" | "H5";
  package_manager?: "pnpm" | "npm" | "yarn";
  include_readme?: boolean;
  include_mock_data?: boolean;
}

export interface AppProjectVersionSnapshot {
  name: string;
  project_code: string;
  target_type: "Web" | "H5";
  status: "draft" | "published" | "archived";
  template_name: string;
  module_count: number;
  component_count: number;
  owner_name: string;
  description: string;
  entry_path: string;
  domain: string;
  latest_version: string;
  last_published_at?: string;
  low_code_page?: AppProjectLowCodePage;
}

export interface AppProjectVersionItem {
  id: number;
  project_id: number;
  project_name: string;
  version_code: string;
  version_name: string;
  change_log: string;
  trigger_type: "manual" | "rollback";
  created_by: string;
  is_current: boolean;
  snapshot: AppProjectVersionSnapshot;
  created_at: string;
  updated_at: string;
  restored_at?: string | null;
  current_version: string;
  project_entry_path: string;
}

export interface AppProjectVersionListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  triggerType?: string;
}

export interface AppProjectVersionPayload {
  version_code?: string;
  version_name: string;
  change_log?: string;
  created_by?: string;
}

export interface AppProjectVersionDifference {
  field: string;
  label: string;
  left_value: string;
  right_value: string;
}

export interface AppProjectVersionCompareResult {
  project_id: number;
  project_name: string;
  left_version: AppProjectVersionItem;
  right_version: AppProjectVersionItem;
  differences: AppProjectVersionDifference[];
}

export interface AppPackageItem {
  id: number;
  project_id: number;
  project_name: string;
  package_code: string;
  package_name: string;
  source_version: string;
  target_type: "Web" | "H5";
  status: "packing" | "success" | "failed";
  artifact_name: string;
  artifact_url: string;
  preview_url: string;
  qr_content: string;
  trigger_type: "manual";
  download_count: number;
  created_by: string;
  summary: string;
  created_at: string;
  updated_at: string;
  version_id?: number | null;
  version_name?: string | null;
}

export interface AppPackageListParams {
  page?: number;
  pageSize?: number;
  projectId?: number;
  status?: string;
  keyword?: string;
}

export interface AppPackagePayload {
  project_id: number;
  version_id?: number;
  target_type?: "Web" | "H5";
  created_by?: string;
  summary?: string;
}

export interface AppReleaseItem {
  id: number;
  project_id: number;
  project_name: string;
  release_code: string;
  release_name: string;
  publish_target: "cloud" | "local";
  environment: string;
  status: "publishing" | "success" | "failed";
  source_version: string;
  package_id?: number | null;
  package_name: string;
  access_url: string;
  domain: string;
  share_url: string;
  published_by: string;
  summary: string;
  created_at: string;
  updated_at: string;
}

export interface AppReleaseListParams {
  page?: number;
  pageSize?: number;
  projectId?: number;
  status?: string;
  publishTarget?: string;
  keyword?: string;
}

export interface AppReleasePayload {
  project_id: number;
  package_id?: number;
  publish_target?: "cloud" | "local";
  environment?: string;
  published_by?: string;
  summary?: string;
}

export interface QuickPublishPayload {
  version?: string;
  environment?: string;
  summary?: string;
  published_by?: string;
}

export interface QuickPublishResult {
  version: AppProjectVersionItem;
  package: AppPackageItem;
  release: AppReleaseItem;
  access_url: string;
  share_url: string;
  release_code: string;
  qr_url: string;
}

export interface DataCollectionSummary {
  rule_count: number;
  active_rule_count: number;
  log_count: number;
  source_type_count: number;
}

export interface DataCollectionRuleItem {
  id: number;
  name: string;
  rule_code: string;
  source_type: "status" | "sensor" | "operation";
  metric_types: string[];
  tenant_code: string;
  device_ids: number[];
  device_count: number;
  interval_seconds: number;
  status: "active" | "disabled";
  latest_run_at: string;
  latest_result: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface DataCollectionRuleListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  status?: string;
  sourceType?: string;
}

export interface DataCollectionRulePayload {
  name: string;
  rule_code?: string;
  source_type: "status" | "sensor" | "operation";
  metric_types?: string[];
  tenant_code?: string;
  device_ids?: number[];
  interval_seconds?: number;
  status?: "active" | "disabled";
  created_by?: string;
}

export interface DataCollectionRuleListResponse extends PaginatedList<DataCollectionRuleItem> {
  summary: DataCollectionSummary;
}

export interface DataCollectionLogItem {
  id: number;
  device_id: number;
  device_name: string;
  product_key: string;
  source_type: string;
  metric_type: string;
  numeric_value: number;
  string_value: string;
  unit: string;
  reported_at: string;
  payload_json: string;
}

export interface DataCollectionLogListParams {
  page?: number;
  pageSize?: number;
  keyword?: string;
  sourceType?: string;
  deviceId?: number;
}

export interface DataTimeseriesOverview {
  storage_mode: string;
  retention_days: number;
  point_count: number;
  device_count: number;
  metric_type_count: number;
  latest_reported_at: string;
  source_types: string[];
  query_capabilities: string[];
  current_environment: string;
}

export interface DataQueryParams {
  page?: number;
  pageSize?: number;
  deviceId?: number;
  sourceType?: string;
  metricType?: string;
  keyword?: string;
  startAt?: string;
  endAt?: string;
}

export interface DataQueryItem {
  id: number;
  device_id: number;
  device_name: string;
  product_key: string;
  tenant_code: string;
  source_type: string;
  metric_type: string;
  numeric_value: number;
  string_value: string;
  unit: string;
  reported_at: string;
  payload_json: string;
}

export interface DataAnalyticsSeriesPoint {
  label: string;
  value: number;
}

export interface DataAnalyticsSummary {
  count: number;
  sum: number;
  average: number;
  minimum: number;
  maximum: number;
  latest_value: number;
  device_count: number;
  metric_count: number;
}

export interface DataAnalyticsResult {
  summary: DataAnalyticsSummary;
  trend_series: DataAnalyticsSeriesPoint[];
  source_breakdown: DataAnalyticsSeriesPoint[];
  device_ranking: DataAnalyticsSeriesPoint[];
}

export interface VisualizationChartDefinition {
  key: string;
  name: string;
  description: string;
  series: DataAnalyticsSeriesPoint[];
  categories?: string[];
}

export interface VisualizationCatalog {
  chart_count: number;
  charts: VisualizationChartDefinition[];
}
