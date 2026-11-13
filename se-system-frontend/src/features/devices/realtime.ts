import { useEffect, useMemo, useRef, useState } from "react";

import {
  createDeviceStatusSocket,
  parseDeviceStatusMessage,
} from "../../services/device-status";
import type { DeviceItem, DeviceStatusSnapshot } from "../../types/api";

export type DeviceRealtimeMap = Record<number, DeviceStatusSnapshot>;
export type DeviceChannelStatus = "connecting" | "connected" | "disconnected";
export type DeviceStatusSourceStatus = "live" | "partial" | "snapshot";

export function isLiveDeviceStatus(statusSource?: string) {
  return Boolean(statusSource?.endsWith("-live"));
}

interface UseDeviceStatusChannelOptions {
  onDisconnected?: () => void;
}

export function buildDeviceRealtimeMap(
  snapshots: DeviceStatusSnapshot[],
): DeviceRealtimeMap {
  return snapshots.reduce<DeviceRealtimeMap>((result, item) => {
    result[item.id] = item;
    return result;
  }, {});
}

export function mergeDevicesWithRealtime<
  T extends {
    id: number;
    status: DeviceItem["status"];
    alarm_info: string;
    last_sync_at?: string;
  },
>(items: T[], realtimeState: DeviceRealtimeMap) {
  return items.map((item) => {
    const realtime = realtimeState[item.id];
    return {
      ...item,
      status: realtime?.status ?? item.status,
      alarm_info: realtime?.alarm_info ?? item.alarm_info,
      reported_at: realtime?.reported_at || item.last_sync_at || "",
      signal_level: realtime?.signal_level ?? null,
      status_source: realtime?.status_source ?? "database-snapshot",
    };
  });
}

export function useDeviceStatusChannel(
  accessToken?: string | null,
  options?: UseDeviceStatusChannelOptions,
) {
  const disconnectCallbackRef = useRef<UseDeviceStatusChannelOptions["onDisconnected"]>(
    options?.onDisconnected,
  );
  const [realtimeState, setRealtimeState] = useState<DeviceRealtimeMap>({});
  const [channelStatus, setChannelStatus] =
    useState<DeviceChannelStatus>("connecting");
  const [lastSnapshotAt, setLastSnapshotAt] = useState("");
  const [sourceStatus, setSourceStatus] = useState<DeviceStatusSourceStatus>("snapshot");
  const [sourceMessage, setSourceMessage] = useState("等待设备状态快照");
  const [refreshedAt, setRefreshedAt] = useState("");
  const [reconnectSequence, setReconnectSequence] = useState(0);
  const reconnectAttemptRef = useRef(0);

  useEffect(() => {
    disconnectCallbackRef.current = options?.onDisconnected;
  }, [options?.onDisconnected]);

  useEffect(() => {
    if (!accessToken) {
      reconnectAttemptRef.current = 0;
      queueMicrotask(() => {
        setRealtimeState({});
        setChannelStatus("disconnected");
        setLastSnapshotAt("");
        setSourceStatus("snapshot");
        setSourceMessage("设备状态通道未连接");
        setRefreshedAt("");
      });
      return undefined;
    }

    queueMicrotask(() => setChannelStatus("connecting"));
    const socket = createDeviceStatusSocket(accessToken);
    let notifiedDisconnected = false;
    let disposed = false;
    let reconnectTimer: number | undefined;

    function notifyDisconnected() {
      if (notifiedDisconnected) {
        return;
      }
      notifiedDisconnected = true;
      disconnectCallbackRef.current?.();
    }

    socket.onopen = () => {
      setChannelStatus("connected");
      reconnectAttemptRef.current = 0;
      notifiedDisconnected = false;
    };

    socket.onmessage = (event) => {
      const parsed = parseDeviceStatusMessage(event.data);
      if (!parsed || parsed.type !== "device_status_snapshot") {
        return;
      }

      setRealtimeState(buildDeviceRealtimeMap(parsed.data));
      setLastSnapshotAt(parsed.timestamp);
      setSourceStatus(parsed.source_status);
      setSourceMessage(parsed.source_message);
      setRefreshedAt(parsed.refreshed_at ?? "");
    };

    socket.onerror = () => {
      setChannelStatus("disconnected");
      socket.close();
    };

    socket.onclose = () => {
      if (disposed) {
        return;
      }
      setRealtimeState({});
      setChannelStatus("disconnected");
      setSourceStatus("snapshot");
      setSourceMessage("设备状态实时通道已断开，正在自动重连");
      setRefreshedAt("");
      notifyDisconnected();

      // 网络恢复采用指数退避重连，最长等待 30 秒，避免断网时形成高频握手。
      const reconnectDelay = Math.min(1_000 * 2 ** reconnectAttemptRef.current, 30_000);
      reconnectAttemptRef.current += 1;
      reconnectTimer = window.setTimeout(() => {
        setReconnectSequence((currentValue) => currentValue + 1);
      }, reconnectDelay);
    };

    return () => {
      disposed = true;
      if (reconnectTimer !== undefined) {
        window.clearTimeout(reconnectTimer);
      }
      socket.close();
    };
  }, [accessToken, reconnectSequence]);

  return useMemo(
    () => ({
      realtimeState,
      channelStatus,
      lastSnapshotAt,
      sourceStatus,
      sourceMessage,
      refreshedAt,
    }),
    [channelStatus, lastSnapshotAt, realtimeState, refreshedAt, sourceMessage, sourceStatus],
  );
}
