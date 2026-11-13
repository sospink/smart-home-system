export interface PlatformConnectivitySnapshot {
  browserOnline: boolean;
  backendReachable: boolean;
  checking: boolean;
  lastRecoveredAt: number | null;
}

type ConnectivityListener = () => void;

const listeners = new Set<ConnectivityListener>();

let snapshot: PlatformConnectivitySnapshot = {
  browserOnline: typeof navigator === "undefined" ? true : navigator.onLine,
  backendReachable: true,
  checking: false,
  lastRecoveredAt: null,
};

function updateSnapshot(next: Partial<PlatformConnectivitySnapshot>) {
  const updated = { ...snapshot, ...next };
  if (
    updated.browserOnline === snapshot.browserOnline &&
    updated.backendReachable === snapshot.backendReachable &&
    updated.checking === snapshot.checking &&
    updated.lastRecoveredAt === snapshot.lastRecoveredAt
  ) {
    return;
  }

  snapshot = updated;
  listeners.forEach((listener) => listener());
}

export function subscribePlatformConnectivity(listener: ConnectivityListener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function getPlatformConnectivitySnapshot() {
  return snapshot;
}

export function isPlatformQueryDataFresh(dataUpdatedAt: number, lastRecoveredAt: number | null) {
  return dataUpdatedAt > 0 && (lastRecoveredAt === null || dataUpdatedAt >= lastRecoveredAt);
}

export function reportBrowserConnectivity(browserOnline: boolean) {
  updateSnapshot({
    browserOnline,
    checking: browserOnline ? snapshot.checking : false,
  });
}

export function reportBackendReachable() {
  const recovered = snapshot.browserOnline && !snapshot.backendReachable;
  updateSnapshot({
    backendReachable: true,
    checking: false,
    lastRecoveredAt: recovered ? Date.now() : snapshot.lastRecoveredAt,
  });
}

export function reportBackendUnreachable() {
  updateSnapshot({
    backendReachable: false,
    checking: false,
  });
}

export function reportBackendChecking(checking: boolean) {
  updateSnapshot({ checking });
}
