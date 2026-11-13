export function resolveSiblingServiceBaseUrl(port: number) {
  if (typeof window === "undefined") {
    return `http://localhost:${port}`;
  }

  const url = new URL(window.location.href);
  url.port = String(port);
  url.pathname = "";
  url.search = "";
  url.hash = "";
  return url.origin;
}

export function resolveConfiguredBaseUrl(configuredUrl: string | undefined, fallbackUrl: string) {
  const target = configuredUrl?.trim() || fallbackUrl;
  return target.replace(/\/$/, "");
}
