import type { DeviceStatusMessage } from "../types/api";

export function createDeviceStatusSocket(token: string) {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const url = new URL(
    "/api/v1/ws/device-status",
    `${protocol}//${window.location.host}`,
  );
  url.searchParams.set("token", token);

  return new WebSocket(url);
}

export function parseDeviceStatusMessage(
  raw: string,
): DeviceStatusMessage | null {
  try {
    return JSON.parse(raw) as DeviceStatusMessage;
  } catch {
    return null;
  }
}
