import { lazy, Suspense, type ComponentType } from "react";
import {
  Navigate,
  RouterProvider,
  createBrowserRouter,
  type RouteObject,
} from "react-router-dom";
import { Spin } from "antd";

import { appMenuItems, flattenMenuItems } from "../config/menu";
import { ConsoleLayout } from "../layouts/console-layout";
import { RequireAuth } from "./require-auth";
import { RouteErrorPage } from "./route-error-page";

function lazyNamedPage(
  loader: () => Promise<Record<string, unknown>>,
  exportName: string,
) {
  return lazy(async () => {
    const pageModule = await loader();
    return { default: pageModule[exportName] as ComponentType };
  });
}

function withRouteErrorBoundary(route: RouteObject): RouteObject {
  const children = "children" in route && route.children
    ? route.children.map(withRouteErrorBoundary)
    : undefined;

  return {
    ...route,
    errorElement: route.errorElement ?? <RouteErrorPage />,
    ...(children ? { children } : {}),
  } as RouteObject;
}

const AdminHomePage = lazyNamedPage(() => import("../pages/admin/admin-home-page"), "AdminHomePage");
const AppProjectsPage = lazyNamedPage(() => import("../pages/admin/app-projects-page"), "AppProjectsPage");
const AppDomainPage = lazyNamedPage(() => import("../pages/admin/app-domain-page"), "AppDomainPage");
const AppPackagesPage = lazyNamedPage(() => import("../pages/admin/app-packages-page"), "AppPackagesPage");
const AppPublishPage = lazyNamedPage(() => import("../pages/admin/app-publish-page"), "AppPublishPage");
const AppSharePage = lazyNamedPage(() => import("../pages/admin/app-share-page"), "AppSharePage");
const AppVersionsPage = lazyNamedPage(() => import("../pages/admin/app-versions-page"), "AppVersionsPage");
const ApiDocsPage = lazyNamedPage(() => import("../pages/admin/api-docs-page"), "ApiDocsPage");
const ApiDebuggerPage = lazyNamedPage(() => import("../pages/admin/api-debugger-page"), "ApiDebuggerPage");
const ApiMQTTPage = lazyNamedPage(() => import("../pages/admin/api-mqtt-page"), "ApiMQTTPage");
const ApiOverviewPage = lazyNamedPage(() => import("../pages/admin/api-overview-page"), "ApiOverviewPage");
const ApiRestPage = lazyNamedPage(() => import("../pages/admin/api-rest-page"), "ApiRestPage");
const ApiWebSocketPage = lazyNamedPage(() => import("../pages/admin/api-websocket-page"), "ApiWebSocketPage");
const AuditLogPage = lazyNamedPage(() => import("../pages/admin/audit-log-page"), "AuditLogPage");
const BaaSDatabasePage = lazyNamedPage(() => import("../pages/admin/baas-database-page"), "BaaSDatabasePage");
const BaaSDeployPage = lazyNamedPage(() => import("../pages/admin/baas-deploy-page"), "BaaSDeployPage");
const BaaSFunctionsPage = lazyNamedPage(() => import("../pages/admin/baas-functions-page"), "BaaSFunctionsPage");
const BaaSOverviewPage = lazyNamedPage(() => import("../pages/admin/baas-overview-page"), "BaaSOverviewPage");
const BaaSSchedulerPage = lazyNamedPage(() => import("../pages/admin/baas-scheduler-page"), "BaaSSchedulerPage");
const BaaSStoragePage = lazyNamedPage(() => import("../pages/admin/baas-storage-page"), "BaaSStoragePage");
const DataAnalyticsPage = lazyNamedPage(() => import("../pages/admin/data-analytics-page"), "DataAnalyticsPage");
const DataCollectionPage = lazyNamedPage(() => import("../pages/admin/data-collection-page"), "DataCollectionPage");
const DataExportPage = lazyNamedPage(() => import("../pages/admin/data-export-page"), "DataExportPage");
const DataQueryPage = lazyNamedPage(() => import("../pages/admin/data-query-page"), "DataQueryPage");
const DataTimeseriesPage = lazyNamedPage(() => import("../pages/admin/data-timeseries-page"), "DataTimeseriesPage");
const DataVisualizationPage = lazyNamedPage(() => import("../pages/admin/data-visualization-page"), "DataVisualizationPage");
const DeveloperDocsPage = lazyNamedPage(() => import("../pages/admin/developer-docs-page"), "DeveloperDocsPage");
const DeveloperSdkPage = lazyNamedPage(() => import("../pages/admin/developer-sdk-page"), "DeveloperSdkPage");
const DeviceGatewayPage = lazyNamedPage(() => import("../pages/admin/device-gateway-page"), "DeviceGatewayPage");
const DeviceListPage = lazyNamedPage(() => import("../pages/admin/device-list-page"), "DeviceListPage");
const DeviceModelsPage = lazyNamedPage(() => import("../pages/admin/device-models-page"), "DeviceModelsPage");
const DeviceMonitorPage = lazyNamedPage(() => import("../pages/admin/device-monitor-page"), "DeviceMonitorPage");
const SceneManagementPage = lazyNamedPage(() => import("../pages/admin/scene-management-page"), "SceneManagementPage");
const DeviceAccessPage = lazyNamedPage(() => import("../pages/admin/device-access-page"), "DeviceAccessPage");
const ExampleLibraryPage = lazyNamedPage(() => import("../pages/admin/example-library-page"), "ExampleLibraryPage");
const RoleManagementPage = lazyNamedPage(() => import("../pages/admin/role-management-page"), "RoleManagementPage");
const SystemDeploymentPage = lazyNamedPage(() => import("../pages/admin/system-deployment-page"), "SystemDeploymentPage");
const TenantManagementPage = lazyNamedPage(() => import("../pages/admin/tenant-management-page"), "TenantManagementPage");
const UserListPage = lazyNamedPage(() => import("../pages/admin/user-list-page"), "UserListPage");
const ComponentLibraryPage = lazyNamedPage(() => import("../pages/ide/component-library-page"), "ComponentLibraryPage");
const CodeEditorPage = lazyNamedPage(() => import("../pages/ide/code-editor-page"), "CodeEditorPage");
const LowCodeEditorPage = lazyNamedPage(() => import("../pages/ide/low-code-editor-page"), "LowCodeEditorPage");
const PreviewPage = lazyNamedPage(() => import("../pages/ide/preview-page"), "PreviewPage");
const PublishPage = lazyNamedPage(() => import("../pages/ide/publish-page"), "PublishPage");
const ProjectWizardPage = lazyNamedPage(() => import("../pages/ide/project-wizard-page"), "ProjectWizardPage");
const SmartHomeComponentsPage = lazyNamedPage(() => import("../pages/ide/smart-home-components-page"), "SmartHomeComponentsPage");
const AmisLaunchPage = lazyNamedPage(() => import("../pages/ide/amis-launch-page"), "AmisLaunchPage");
const TemplateDetailPage = lazyNamedPage(() => import("../pages/ide/template-detail-page"), "TemplateDetailPage");
const TemplateImportPage = lazyNamedPage(() => import("../pages/ide/template-import-page"), "TemplateImportPage");
const TemplateLibraryPage = lazyNamedPage(() => import("../pages/ide/template-library-page"), "TemplateLibraryPage");
const TemplateScaffoldPage = lazyNamedPage(() => import("../pages/ide/template-scaffold-page"), "TemplateScaffoldPage");
const LoginPage = lazyNamedPage(() => import("../pages/login-page"), "LoginPage");
const ScreenDashboardListPage = lazyNamedPage(() => import("../pages/screen/screen-dashboard-list-page"), "ScreenDashboardListPage");
const ContractPlaceholderPage = lazyNamedPage(() => import("../pages/shared/contract-placeholder-page"), "ContractPlaceholderPage");

const implementedRouteMap = new Map([
  ["/admin/dashboard", <AdminHomePage />],
  ["/admin/baas/overview", <BaaSOverviewPage />],
  ["/admin/baas/functions", <BaaSFunctionsPage />],
  ["/admin/baas/deploy", <BaaSDeployPage />],
  ["/admin/baas/database", <BaaSDatabasePage />],
  ["/admin/baas/storage", <BaaSStoragePage />],
  ["/admin/baas/scheduler", <BaaSSchedulerPage />],
  ["/admin/data/collection", <DataCollectionPage />],
  ["/admin/data/timeseries", <DataTimeseriesPage />],
  ["/admin/data/query", <DataQueryPage />],
  ["/admin/data/analytics", <DataAnalyticsPage />],
  ["/admin/data/visualization", <DataVisualizationPage />],
  ["/admin/data/export", <DataExportPage />],
  ["/admin/apps/projects", <AppProjectsPage />],
  ["/admin/apps/domain", <AppDomainPage />],
  ["/admin/apps/package", <AppPackagesPage />],
  ["/admin/apps/publish", <AppPublishPage />],
  ["/admin/apps/share", <AppSharePage />],
  ["/admin/apps/versions", <AppVersionsPage />],
  ["/admin/devices/list", <DeviceListPage />],
  ["/admin/devices/gateway", <DeviceGatewayPage />],
  ["/admin/devices/models", <DeviceModelsPage />],
  ["/admin/devices/monitor", <DeviceMonitorPage />],
  ["/admin/devices/scenes", <SceneManagementPage />],
  ["/admin/system/device-access", <DeviceAccessPage />],
  ["/admin/system/deployment", <SystemDeploymentPage />],
  ["/admin/system/roles", <RoleManagementPage />],
  ["/admin/system/tenants", <TenantManagementPage />],
  ["/admin/system/users", <UserListPage />],
  ["/admin/api/overview", <ApiOverviewPage />],
  ["/admin/api/rest", <ApiRestPage />],
  ["/admin/api/websocket", <ApiWebSocketPage />],
  ["/admin/api/mqtt", <ApiMQTTPage />],
  ["/admin/api/docs", <ApiDocsPage />],
  ["/admin/api/debugger", <ApiDebuggerPage />],
  ["/admin/developer/docs", <DeveloperDocsPage />],
  ["/admin/developer/sdk", <DeveloperSdkPage />],
  ["/admin/developer/examples", <ExampleLibraryPage />],
  ["/admin/system/audit", <AuditLogPage />],
  ["/ide/templates", <TemplateLibraryPage />],
  ["/ide/templates/detail", <Navigate to="/ide/templates/lighting-center" replace />],
  ["/ide/templates/import", <TemplateImportPage />],
  ["/ide/projects/new", <ProjectWizardPage />],
  ["/ide/code-editor", <CodeEditorPage />],
  ["/ide/components", <ComponentLibraryPage />],
  ["/ide/components/smart-home", <SmartHomeComponentsPage />],
  ["/ide/designer", <Navigate to="/ide/editor" replace />],
  ["/ide/editor", <LowCodeEditorPage />],
  ["/ide/preview", <PreviewPage />],
  ["/ide/publish", <PublishPage />],
  ["/ide/scaffold", <TemplateScaffoldPage />],
  ["/screen/dashboard", <ScreenDashboardListPage />],
]);

const placeholderRoutes = flattenMenuItems(appMenuItems)
  .filter((item) => item.path && !implementedRouteMap.has(item.path))
  .map((item) => ({
    path: item.path!,
    element: <ContractPlaceholderPage />,
  }));

const router = createBrowserRouter([
  {
    path: "/login",
    element: <LoginPage />,
    errorElement: <RouteErrorPage />,
  },
  {
    element: <RequireAuth />,
    errorElement: <RouteErrorPage />,
    children: [
      {
        path: "/ide/amis-launch",
        element: <AmisLaunchPage />,
      },
      {
        element: <ConsoleLayout />,
        errorElement: <RouteErrorPage />,
        children: [
          {
            path: "/",
            element: <Navigate to="/admin/dashboard" replace />,
          },
          {
            path: "/admin",
            element: <Navigate to="/admin/dashboard" replace />,
          },
          {
            path: "/admin/dashboard",
            element: <AdminHomePage />,
          },
          {
            path: "/admin/baas/overview",
            element: <BaaSOverviewPage />,
          },
          {
            path: "/admin/baas/functions",
            element: <BaaSFunctionsPage />,
          },
          {
            path: "/admin/baas/deploy",
            element: <BaaSDeployPage />,
          },
          {
            path: "/admin/baas/database",
            element: <BaaSDatabasePage />,
          },
          {
            path: "/admin/baas/storage",
            element: <BaaSStoragePage />,
          },
          {
            path: "/admin/baas/scheduler",
            element: <BaaSSchedulerPage />,
          },
          {
            path: "/admin/data/collection",
            element: <DataCollectionPage />,
          },
          {
            path: "/admin/data/timeseries",
            element: <DataTimeseriesPage />,
          },
          {
            path: "/admin/data/query",
            element: <DataQueryPage />,
          },
          {
            path: "/admin/data/analytics",
            element: <DataAnalyticsPage />,
          },
          {
            path: "/admin/data/visualization",
            element: <DataVisualizationPage />,
          },
          {
            path: "/admin/data/export",
            element: <DataExportPage />,
          },
          {
            path: "/admin/apps/projects",
            element: <AppProjectsPage />,
          },
          {
            path: "/admin/apps/package",
            element: <AppPackagesPage />,
          },
          {
            path: "/admin/apps/domain",
            element: <AppDomainPage />,
          },
          {
            path: "/admin/apps/publish",
            element: <AppPublishPage />,
          },
          {
            path: "/admin/apps/share",
            element: <AppSharePage />,
          },
          {
            path: "/admin/apps/versions",
            element: <AppVersionsPage />,
          },
          {
            path: "/admin/users",
            element: <Navigate to="/admin/system/users" replace />,
          },
          {
            path: "/admin/system/users",
            element: <UserListPage />,
          },
          {
            path: "/admin/system/roles",
            element: <RoleManagementPage />,
          },
          {
            path: "/admin/system/device-access",
            element: <DeviceAccessPage />,
          },
          {
            path: "/admin/system/tenants",
            element: <TenantManagementPage />,
          },
          {
            path: "/admin/devices",
            element: <Navigate to="/admin/devices/list" replace />,
          },
          {
            path: "/admin/devices/list",
            element: <DeviceListPage />,
          },
          {
            path: "/admin/devices/gateway",
            element: <DeviceGatewayPage />,
          },
          {
            path: "/admin/devices/models",
            element: <DeviceModelsPage />,
          },
          {
            path: "/admin/devices/monitor",
            element: <DeviceMonitorPage />,
          },
          {
            path: "/admin/devices/scenes",
            element: <SceneManagementPage />,
          },
          {
            path: "/admin/api-debug",
            element: <Navigate to="/admin/api/debugger" replace />,
          },
          {
            path: "/admin/api/overview",
            element: <ApiOverviewPage />,
          },
          {
            path: "/admin/api/rest",
            element: <ApiRestPage />,
          },
          {
            path: "/admin/api/websocket",
            element: <ApiWebSocketPage />,
          },
          {
            path: "/admin/api/mqtt",
            element: <ApiMQTTPage />,
          },
          {
            path: "/admin/api/docs",
            element: <ApiDocsPage />,
          },
          {
            path: "/admin/api/debugger",
            element: <ApiDebuggerPage />,
          },
          {
            path: "/admin/developer/sdk",
            element: <DeveloperSdkPage />,
          },
          {
            path: "/admin/developer/docs",
            element: <DeveloperDocsPage />,
          },
          {
            path: "/admin/developer/examples",
            element: <ExampleLibraryPage />,
          },
          {
            path: "/admin/system/audit",
            element: <AuditLogPage />,
          },
          {
            path: "/admin/system/deployment",
            element: <SystemDeploymentPage />,
          },
          {
            path: "/ide",
            element: <Navigate to="/ide/editor" replace />,
          },
          {
            path: "/ide/projects/new",
            element: <ProjectWizardPage />,
          },
          {
            path: "/ide/templates",
            element: <TemplateLibraryPage />,
          },
          {
            path: "/ide/templates/detail",
            element: <Navigate to="/ide/templates/lighting-center" replace />,
          },
          {
            path: "/ide/templates/import",
            element: <TemplateImportPage />,
          },
          {
            path: "/ide/templates/:templateCode",
            element: <TemplateDetailPage />,
          },
          {
            path: "/ide/code-editor",
            element: <CodeEditorPage />,
          },
          {
            path: "/ide/components",
            element: <ComponentLibraryPage />,
          },
          {
            path: "/ide/components/smart-home",
            element: <SmartHomeComponentsPage />,
          },
          {
            path: "/ide/designer",
            element: <Navigate to="/ide/editor" replace />,
          },
          {
            path: "/ide/editor",
            element: <LowCodeEditorPage />,
          },
          {
            path: "/ide/preview",
            element: <PreviewPage />,
          },
          {
            path: "/ide/publish",
            element: <PublishPage />,
          },
          {
            path: "/ide/publish/:projectId",
            element: <PublishPage />,
          },
          {
            path: "/ide/scaffold",
            element: <TemplateScaffoldPage />,
          },
          {
            path: "/screen",
            element: <Navigate to="/screen/dashboard" replace />,
          },
          {
            path: "/screen/dashboard",
            element: <ScreenDashboardListPage />,
          },
          ...placeholderRoutes,
        ],
      },
    ],
  },
  {
    path: "*",
    element: <Navigate to="/" replace />,
  },
].map(withRouteErrorBoundary));

export function AppRouter() {
  return (
    <Suspense fallback={<Spin fullscreen size="large" tip="页面加载中" />}>
      <RouterProvider router={router} future={{ v7_startTransition: true }} />
    </Suspense>
  );
}
