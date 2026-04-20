import { useEffect, useMemo, useRef, useState } from "react";

import {
  createDeviceStatusSocket,
  parseDeviceStatusMessage,
} from "../../services/device-status";
import type { DeviceItem, DeviceStatusSnapshot } from "../../types/api";

export type DeviceRealtimeMap = Record<number, DeviceStatusSnapshot>;
export type DeviceChannelStatus = "connecting" | "connected" | "disconnected";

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
    updated_at: string;
  },
>(items: T[], realtimeState: DeviceRealtimeMap) {
  return items.map((item) => {
    const realtime = realtimeState[item.id];
    return {
      ...item,
      status: realtime?.status ?? item.status,
      reported_at: realtime?.reported_at ?? item.updated_at,
      signal_level: realtime?.signal_level ?? 0,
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

  useEffect(() => {
    disconnectCallbackRef.current = options?.onDisconnected;
  }, [options?.onDisconnected]);

  useEffect(() => {
    if (!accessToken) {
      setRealtimeState({});
      setChannelStatus("disconnected");
      setLastSnapshotAt("");
      return undefined;
    }

    setChannelStatus("connecting");
    const socket = createDeviceStatusSocket(accessToken);
    let notifiedDisconnected = false;

    function notifyDisconnected() {
      if (notifiedDisconnected) {
        return;
      }
      notifiedDisconnected = true;
      disconnectCallbackRef.current?.();
    }

    socket.onopen = () => {
      setChannelStatus("connected");
      notifiedDisconnected = false;
    };

    socket.onmessage = (event) => {
      const parsed = parseDeviceStatusMessage(event.data);
      if (!parsed || parsed.type !== "device_status_snapshot") {
        return;
      }

      setRealtimeState(buildDeviceRealtimeMap(parsed.data));
      setLastSnapshotAt(parsed.timestamp);
    };

    socket.onerror = () => {
      setChannelStatus("disconnected");
      notifyDisconnected();
    };

    socket.onclose = () => {
      setChannelStatus("disconnected");
      notifyDisconnected();
    };

    return () => {
      socket.close();
    };
  }, [accessToken]);

  return useMemo(
    () => ({
      realtimeState,
      channelStatus,
      lastSnapshotAt,
    }),
    [channelStatus, lastSnapshotAt, realtimeState],
  );
}
