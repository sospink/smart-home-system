import axios, {AxiosRequestConfig} from 'axios';

export interface AmisSSOTicketResult {
  ticket: string;
  expiresIn: number;
}

export interface AmisSessionResult {
  token: {
    tokenValue: string;
    tokenName: string;
    isLogin: boolean;
    loginId: string;
  };
  userinfo: {
    id: string;
    username: string;
    displayName: string;
    roleCode: string;
  };
  workspace: {
    tenantCode: string;
    workspaceName: string;
  };
}

export interface AmisProjectPageResult {
  project: {
    id: number;
    name: string;
    project_code: string;
    target_type: 'Web' | 'H5';
    template_name: string;
    owner_name: string;
  };
  schema_json: string;
  component_count: number;
  last_saved_at: string;
  has_custom_schema: boolean;
  editor_status: string;
}

export interface SmartHomeAPIPreset {
  label: string;
  method: 'GET' | 'POST';
  api: string;
  description: string;
  publicReadable: boolean;
}

export const SMART_HOME_API_PRESETS: SmartHomeAPIPreset[] = [
  {
    label: '设备列表',
    method: 'GET',
    api: '/api/v1/devices',
    description: '读取当前工作空间下的设备清单，可用于表格、列表和统计卡。',
    publicReadable: true
  },
  {
    label: '数据统计分析',
    method: 'GET',
    api: '/api/v1/data/analytics',
    description: '读取能耗、环境和设备采集数据的统计摘要与趋势序列。',
    publicReadable: true
  },
  {
    label: '数据可视化目录',
    method: 'GET',
    api: '/api/v1/data/visualization',
    description: '读取不少于 10 种图表类型的可视化配置与示例数据。',
    publicReadable: true
  },
  {
    label: '时序数据查询',
    method: 'GET',
    api: '/api/v1/data/query',
    description: '按设备、指标和时间范围读取采集数据。',
    publicReadable: true
  },
  {
    label: '设备控制',
    method: 'POST',
    api: '/api/v1/devices/:id/control',
    description: '控制类接口需要登录和权限校验，公开 H5 暂不放行。',
    publicReadable: false
  }
];

interface ApiResponse<T> {
  code: number;
  data: T;
  message: string;
}

export const apiClient = axios.create({
  baseURL: '/api/amis',
  timeout: 20000,
  withCredentials: true
});

export async function request<T>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  const response = await apiClient.request<ApiResponse<T>>({
    url,
    ...config
  });

  if (response.data.code !== 200) {
    throw new Error(response.data.message || '请求失败');
  }

  return response.data.data;
}

export function getSession() {
  return request<AmisSessionResult>('/sys/session', {method: 'get'});
}

export function consumeSSOTicket(ticket: string) {
  return request<AmisSessionResult>('/sys/sso-login', {
    method: 'post',
    data: {ticket}
  });
}

export function getProjectPage(projectId: number) {
  return request<AmisProjectPageResult>('/project/page', {
    method: 'get',
    params: {projectId}
  });
}

export function saveProjectPage(projectId: number, schemaJSON: string) {
  return request<AmisProjectPageResult>('/project/page/save', {
    method: 'post',
    data: {
      project_id: projectId,
      schema_json: schemaJSON
    }
  });
}

export function resetProjectPage(projectId: number) {
  return request<AmisProjectPageResult>('/project/page/reset', {
    method: 'post',
    data: {project_id: projectId}
  });
}
