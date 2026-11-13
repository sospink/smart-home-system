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
    description: '读取不少于 10 种图表类型的可视化配置与当前工作空间真实遥测。',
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

interface ApiErrorPayload {
  message?: string;
  msg?: string;
}

export const apiClient = axios.create({
  baseURL: '/api/amis',
  timeout: 20000,
  withCredentials: true,
  headers: {
    Accept: 'application/json'
  }
});

let amisAccessToken = '';
const amisTokenStorageKey = 'smart-home-amis-token';
export const amisSessionExpiredEvent = 'smart-home-amis-session-expired';

export function readAmisAccessToken() {
  if (amisAccessToken) {
    return amisAccessToken;
  }

  try {
    amisAccessToken = window.sessionStorage.getItem(amisTokenStorageKey) || '';
  } catch {
    amisAccessToken = '';
  }

  return amisAccessToken;
}

export function setAmisAccessToken(token: string) {
  amisAccessToken = token;
  if (!amisAccessToken) {
    return;
  }

  try {
    window.sessionStorage.setItem(amisTokenStorageKey, amisAccessToken);
  } catch {
    // 浏览器禁用 sessionStorage 时仍保留内存态 Token，保证本次 SSO 跳转可用。
  }
}

export function clearAmisAccessToken() {
  amisAccessToken = '';

  try {
    window.sessionStorage.removeItem(amisTokenStorageKey);
  } catch {
    // 浏览器禁用 sessionStorage 时只清理内存态 Token。
  }
}

export function notifyAmisSessionExpired() {
  clearAmisAccessToken();
  window.dispatchEvent(new Event(amisSessionExpiredEvent));
}

function persistAmisToken(result: AmisSessionResult) {
  setAmisAccessToken(result.token.tokenValue || '');
}

apiClient.interceptors.request.use(config => {
  const token = readAmisAccessToken();
  if (token) {
    config.headers = config.headers || {};
    config.headers['amis-token'] = token;
  }

  return config;
});

export async function request<T>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  try {
    const response = await apiClient.request<ApiResponse<T>>({
      url,
      ...config
    });

    if (response.data.code !== 200) {
      throw new Error(response.data.message || '平台接口请求失败');
    }

    return response.data.data;
  } catch (error) {
    if (error instanceof Error && !axios.isAxiosError(error)) {
      throw error;
    }

    if (axios.isAxiosError(error)) {
      const payload = error.response?.data as ApiErrorPayload | undefined;
      const message = payload?.message || payload?.msg;
      if (error.response?.status === 401) {
        notifyAmisSessionExpired();
        throw new Error('当前会话已过期，请从主平台重新打开低代码工作台');
      }
      if (message) {
        throw new Error(message);
      }
      if (!error.response) {
        throw new Error('无法连接平台后端，请检查服务状态和网络连接');
      }
      throw new Error(`平台接口请求失败：HTTP ${error.response.status}`);
    }

    throw new Error('平台接口请求失败');
  }
}

export function getSession() {
  return request<AmisSessionResult>('/sys/session', {method: 'get'});
}

export function restoreAmisTokenFromSearch(searchParams: URLSearchParams) {
  const token = searchParams.get('amisToken') || '';
  if (token) {
    setAmisAccessToken(token);
  }

  return readAmisAccessToken();
}

export function consumeSSOTicket(ticket: string) {
  return request<AmisSessionResult>('/sys/sso-login', {
    method: 'post',
    data: {ticket}
  }).then(result => {
    persistAmisToken(result);
    return result;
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
