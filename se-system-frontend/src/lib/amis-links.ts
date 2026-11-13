export type AmisLaunchMode = "editor" | "preview";

import { resolveConfiguredBaseUrl, resolveSiblingServiceBaseUrl } from "./subsystem-url";

const amisEditorBaseUrl = resolveConfiguredBaseUrl(
  import.meta.env.VITE_AMIS_EDITOR_URL,
  import.meta.env.DEV ? resolveSiblingServiceBaseUrl(18083) : "/amis-editor",
);

export function buildAmisRedirectUrl(mode: AmisLaunchMode, projectId: number, ticket: string) {
  const redirectSearchParams = new URLSearchParams({
    projectId: String(projectId),
  });
  const redirectPath = `/${mode}?${redirectSearchParams.toString()}`;

  return `${amisEditorBaseUrl}/#/sso?ticket=${encodeURIComponent(ticket)}&redirect=${encodeURIComponent(redirectPath)}`;
}

export function buildAmisLauncherUrl(mode: AmisLaunchMode, projectId: number) {
  const searchParams = new URLSearchParams({
    mode,
    projectId: String(projectId),
  });

  return `/ide/amis-launch?${searchParams.toString()}`;
}
