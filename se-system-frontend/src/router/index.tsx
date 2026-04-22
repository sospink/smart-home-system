import {
  Navigate,
  RouterProvider,
  createBrowserRouter,
} from "react-router-dom";

import { appMenuItems, flattenMenuItems } from "../config/menu";
import { ConsoleLayout } from "../layouts/console-layout";
import { AdminHomePage } from "../pages/admin/admin-home-page";
import { AppProjectsPage } from "../pages/admin/app-projects-page";
import { AppDomainPage } from "../pages/admin/app-domain-page";
import { AppPackagesPage } from "../pages/admin/app-packages-page";
import { AppPublishPage } from "../pages/admin/app-publish-page";
import { AppSharePage } from "../pages/admin/app-share-page";
import { AppVersionsPage } from "../pages/admin/app-versions-page";
import { ApiDocsPage } from "../pages/admin/api-docs-page";
import { ApiDebuggerPage } from "../pages/admin/api-debugger-page";
import { ApiMQTTPage } from "../pages/admin/api-mqtt-page";
import { ApiOverviewPage } from "../pages/admin/api-overview-page";
import { ApiRestPage } from "../pages/admin/api-rest-page";
import { ApiWebSocketPage } from "../pages/admin/api-websocket-page";
import { AuditLogPage } from "../pages/admin/audit-log-page";
import { BaaSDatabasePage } from "../pages/admin/baas-database-page";
import { BaaSDeployPage } from "../pages/admin/baas-deploy-page";
import { BaaSFunctionsPage } from "../pages/admin/baas-functions-page";
import { BaaSOverviewPage } from "../pages/admin/baas-overview-page";
import { BaaSSchedulerPage } from "../pages/admin/baas-scheduler-page";
import { BaaSStoragePage } from "../pages/admin/baas-storage-page";
import { DataAnalyticsPage } from "../pages/admin/data-analytics-page";
import { DataCollectionPage } from "../pages/admin/data-collection-page";
import { DataExportPage } from "../pages/admin/data-export-page";
import { DataQueryPage } from "../pages/admin/data-query-page";
import { DataTimeseriesPage } from "../pages/admin/data-timeseries-page";
import { DataVisualizationPage } from "../pages/admin/data-visualization-page";
import { DeveloperDocsPage } from "../pages/admin/developer-docs-page";
import { DeveloperSdkPage } from "../pages/admin/developer-sdk-page";
import { DeviceGatewayPage } from "../pages/admin/device-gateway-page";
import { DeviceListPage } from "../pages/admin/device-list-page";
import { DeviceModelsPage } from "../pages/admin/device-models-page";
import { DeviceMonitorPage } from "../pages/admin/device-monitor-page";
import { DeviceAccessPage } from "../pages/admin/device-access-page";
import { ExampleLibraryPage } from "../pages/admin/example-library-page";
import { RoleManagementPage } from "../pages/admin/role-management-page";
import { SystemDeploymentPage } from "../pages/admin/system-deployment-page";
import { TenantManagementPage } from "../pages/admin/tenant-management-page";
import { UserListPage } from "../pages/admin/user-list-page";
import { ComponentLibraryPage } from "../pages/ide/component-library-page";
import { CodeEditorPage } from "../pages/ide/code-editor-page";
import { LowCodeEditorPage } from "../pages/ide/low-code-editor-page";
import { PreviewPage } from "../pages/ide/preview-page";
import { PublishPage } from "../pages/ide/publish-page";
import { ProjectWizardPage } from "../pages/ide/project-wizard-page";
import { SmartHomeComponentsPage } from "../pages/ide/smart-home-components-page";
import { TemplateDetailPage } from "../pages/ide/template-detail-page";
import { TemplateImportPage } from "../pages/ide/template-import-page";
import { TemplateLibraryPage } from "../pages/ide/template-library-page";
import { TemplateScaffoldPage } from "../pages/ide/template-scaffold-page";
import { LoginPage } from "../pages/login-page";
import { ScreenDashboardListPage } from "../pages/screen/screen-dashboard-list-page";
import { ContractPlaceholderPage } from "../pages/shared/contract-placeholder-page";
import { RequireAuth } from "./require-auth";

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
  },
  {
    element: <RequireAuth />,
    children: [
      {
        element: <ConsoleLayout />,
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
]);

export function AppRouter() {
  return <RouterProvider router={router} />;
}
