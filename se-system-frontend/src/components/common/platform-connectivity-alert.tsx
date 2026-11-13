import { ReloadOutlined } from "@ant-design/icons";
import { useQueryClient } from "@tanstack/react-query";
import { Alert, Button } from "antd";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";

import {
  getPlatformConnectivitySnapshot,
  reportBrowserConnectivity,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { probePlatformService } from "../../lib/request";

const recoveryMessageDuration = 6_000;
const reconnectInterval = 5_000;
const healthyProbeInterval = 15_000;

export function PlatformConnectivityAlert() {
  const queryClient = useQueryClient();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [showRecovery, setShowRecovery] = useState(false);
  const handledRecoveryAt = useRef<number | null>(null);

  useEffect(() => {
    const handleOffline = () => reportBrowserConnectivity(false);
    const handleOnline = () => {
      reportBrowserConnectivity(true);
      void probePlatformService();
    };

    window.addEventListener("offline", handleOffline);
    window.addEventListener("online", handleOnline);
    reportBrowserConnectivity(navigator.onLine);
    void probePlatformService();

    return () => {
      window.removeEventListener("offline", handleOffline);
      window.removeEventListener("online", handleOnline);
    };
  }, []);

  useEffect(() => {
    if (!connectivity.browserOnline || !connectivity.backendReachable) {
      return undefined;
    }

    const timer = window.setInterval(() => {
      void probePlatformService();
    }, healthyProbeInterval);
    return () => window.clearInterval(timer);
  }, [connectivity.backendReachable, connectivity.browserOnline]);

  useEffect(() => {
    if (connectivity.browserOnline && !connectivity.backendReachable) {
      void probePlatformService();
      const timer = window.setInterval(() => {
        void probePlatformService();
      }, reconnectInterval);
      return () => window.clearInterval(timer);
    }

    return undefined;
  }, [connectivity.backendReachable, connectivity.browserOnline]);

  useEffect(() => {
    if (
      !connectivity.lastRecoveredAt ||
      connectivity.lastRecoveredAt === handledRecoveryAt.current
    ) {
      return;
    }

    handledRecoveryAt.current = connectivity.lastRecoveredAt;
    void queryClient.invalidateQueries({
      refetchType: "active",
      type: "all",
    });
    const showTimer = window.setTimeout(() => setShowRecovery(true), 0);
    const hideTimer = window.setTimeout(
      () => setShowRecovery(false),
      recoveryMessageDuration,
    );
    return () => {
      window.clearTimeout(showTimer);
      window.clearTimeout(hideTimer);
    };
  }, [connectivity.lastRecoveredAt, queryClient]);

  if (!connectivity.browserOnline) {
    return (
      <Alert
        className="platform-connectivity-alert"
        showIcon
        type="error"
        message="网络连接已断开"
        description="依赖网络的动态数据和操作已暂时不可用，网络恢复后会自动重新加载。"
      />
    );
  }

  if (!connectivity.backendReachable) {
    return (
      <Alert
        className="platform-connectivity-alert"
        showIcon
        type="warning"
        message="平台服务暂不可达"
        description="依赖平台服务的数据和操作已暂时不可用，系统正在自动重连。"
        action={(
          <Button
            size="small"
            icon={<ReloadOutlined />}
            loading={connectivity.checking}
            onClick={() => void probePlatformService()}
          >
            立即重试
          </Button>
        )}
      />
    );
  }

  if (showRecovery) {
    return (
      <Alert
        className="platform-connectivity-alert"
        showIcon
        type="success"
        message="平台服务已恢复"
        description="当前页面数据已自动重新加载。"
      />
    );
  }

  return null;
}
