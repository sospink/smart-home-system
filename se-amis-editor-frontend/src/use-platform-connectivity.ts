import {useCallback, useEffect, useRef, useState} from 'react';

import {getSession} from './api';

const connectivityProbeInterval = 5000;

// 独立 Amis 子系统需自行验证平台会话，避免后端断开后继续展示旧画布数据。
export function usePlatformConnectivity(enabled: boolean) {
  const [reachable, setReachable] = useState(true);
  const [checking, setChecking] = useState(false);
  const probeInFlight = useRef(false);

  const probe = useCallback(async () => {
    if (!enabled || probeInFlight.current) {
      return;
    }

    probeInFlight.current = true;
    setChecking(true);
    try {
      await getSession();
      setReachable(true);
    } catch {
      setReachable(false);
    } finally {
      probeInFlight.current = false;
      setChecking(false);
    }
  }, [enabled]);

  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleOffline = () => setReachable(false);
    const handleOnline = () => void probe();
    window.addEventListener('offline', handleOffline);
    window.addEventListener('online', handleOnline);
    const timer = window.setInterval(() => void probe(), connectivityProbeInterval);

    return () => {
      window.removeEventListener('offline', handleOffline);
      window.removeEventListener('online', handleOnline);
      window.clearInterval(timer);
    };
  }, [enabled, probe]);

  return {reachable, checking, probe};
}
