export class SmartHomeApiError extends Error {
  constructor(message, details = {}) {
    super(message);
    this.name = "SmartHomeApiError";
    this.status = details.status;
    this.payload = details.payload;
  }
}

function normalizeBaseURL(baseURL) {
  const defaultBaseURL = typeof window === "undefined" ? "http://localhost:8081/api/v1" : "/api/v1";
  const value = (baseURL || defaultBaseURL).trim();
  return value.endsWith("/") ? value.slice(0, -1) : value;
}

function cleanParams(params = {}) {
  return Object.fromEntries(
    Object.entries(params).filter(([, value]) => value !== undefined && value !== null && value !== ""),
  );
}

function buildQuery(params = {}) {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(cleanParams(params))) {
    query.set(key, String(value));
  }
  const text = query.toString();
  return text ? `?${text}` : "";
}

function readMessage(payload, fallback) {
  if (payload && typeof payload === "object") {
    return payload.message || payload.error || fallback;
  }
  return fallback;
}

export class SmartHomeClient {
  constructor(options = {}) {
    this.baseURL = normalizeBaseURL(options.baseURL);
    this.accessToken = options.accessToken || "";

    this.auth = {
      login: (username, password) => this.request("/auth/login", {
        method: "POST",
        auth: false,
        body: { username, password },
      }),
      refresh: (refreshToken) => this.request("/auth/refresh", {
        method: "POST",
        auth: false,
        body: { refresh_token: refreshToken },
      }),
    };

    this.devices = {
      list: (params = {}) => this.request(`/devices${buildQuery(params)}`),
      get: (deviceId) => this.request(`/devices/${deviceId}`),
      control: (deviceId, command) => this.request(`/devices/${deviceId}/control`, {
        method: "POST",
        body: { command },
      }),
    };

    this.data = {
      query: (params = {}) => this.request(`/data/query${buildQuery(params)}`),
      analytics: (params = {}) => this.request(`/data/analytics${buildQuery(params)}`),
    };

    this.releases = {
      list: (params = {}) => this.request(`/releases${buildQuery(params)}`),
    };

    this.audit = {
      logs: () => this.request("/audit/logs"),
    };

    this.workspaces = {
      list: (params = {}) => this.request(`/tenants${buildQuery(params)}`),
      switch: (workspaceId) => this.request(`/tenants/${workspaceId}/switch`, {
        method: "POST",
      }),
    };
  }

  setAccessToken(accessToken) {
    this.accessToken = accessToken || "";
  }

  async request(path, options = {}) {
    const method = options.method || "GET";
    const shouldAuth = options.auth !== false;
    const headers = {
      Accept: "application/json",
      ...(options.body ? { "Content-Type": "application/json" } : {}),
      ...(options.headers || {}),
    };

    if (shouldAuth && this.accessToken) {
      headers.Authorization = `Bearer ${this.accessToken}`;
    }

    const response = await fetch(`${this.baseURL}${path}`, {
      method,
      headers,
      body: options.body ? JSON.stringify(options.body) : undefined,
    });

    const contentType = response.headers.get("content-type") || "";
    const payload = contentType.includes("application/json")
      ? await response.json()
      : await response.text();

    const code = payload && typeof payload === "object" ? payload.code : undefined;
    if (!response.ok || (typeof code === "number" && code >= 400)) {
      throw new SmartHomeApiError(
        readMessage(payload, `平台接口调用失败：${response.status}`),
        { status: response.status, payload },
      );
    }

    if (payload && typeof payload === "object" && Object.prototype.hasOwnProperty.call(payload, "data")) {
      return payload.data;
    }

    return payload;
  }
}
