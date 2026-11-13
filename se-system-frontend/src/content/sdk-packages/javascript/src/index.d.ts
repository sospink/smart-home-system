export type DeviceControlCommand = "turn_on" | "turn_off" | "disable" | "enable" | "reboot";

export interface SmartHomeClientOptions {
  baseURL?: string;
  accessToken?: string;
}

export interface RequestOptions {
  method?: string;
  auth?: boolean;
  headers?: Record<string, string>;
  body?: unknown;
}

export class SmartHomeApiError extends Error {
  status?: number;
  payload?: unknown;
}

export class SmartHomeClient {
  constructor(options?: SmartHomeClientOptions);
  auth: {
    login(username: string, password: string): Promise<unknown>;
    refresh(refreshToken: string): Promise<unknown>;
  };
  devices: {
    list(params?: Record<string, string | number | undefined>): Promise<unknown>;
    get(deviceId: number): Promise<unknown>;
    control(deviceId: number, command: DeviceControlCommand): Promise<unknown>;
  };
  data: {
    query(params?: Record<string, string | number | undefined>): Promise<unknown>;
    analytics(params?: Record<string, string | number | undefined>): Promise<unknown>;
  };
  releases: {
    list(params?: Record<string, string | number | undefined>): Promise<unknown>;
  };
  audit: {
    logs(): Promise<unknown>;
  };
  workspaces: {
    list(params?: Record<string, string | number | undefined>): Promise<unknown>;
    switch(workspaceId: number): Promise<unknown>;
  };
  setAccessToken(accessToken: string): void;
  request(path: string, options?: RequestOptions): Promise<unknown>;
}
