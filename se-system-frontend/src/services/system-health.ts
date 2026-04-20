export interface SystemHealthStatus {
  mysql: "up" | "down";
  redis: "up" | "down";
  time: string;
}

interface SystemHealthResponse {
  message: string;
  data: SystemHealthStatus;
}

export async function getSystemHealthStatus() {
  const response = await fetch("/healthz", {
    headers: {
      Accept: "application/json",
    },
  });

  if (!response.ok) {
    throw new Error("获取服务健康状态失败");
  }

  const payload = (await response.json()) as SystemHealthResponse;
  return payload.data;
}
