import {
  ApiOutlined,
  AppstoreOutlined,
  AuditOutlined,
  BuildOutlined,
  CloudServerOutlined,
  CodeOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
  DesktopOutlined,
  DashboardOutlined,
  EyeOutlined,
  LaptopOutlined,
  MonitorOutlined,
  ReadOutlined,
  RocketOutlined,
  ShareAltOutlined,
  TeamOutlined,
} from '@ant-design/icons'
import type { ReactNode } from 'react'

export interface AppMenuItem {
  key?: string
  path?: string
  name: string
  icon?: ReactNode
  description?: string
  routes?: AppMenuItem[]
}

export const appMenuItems: AppMenuItem[] = [
  {
    key: 'menu-dashboard',
    path: '/admin/dashboard',
    name: '管理控制台首页',
    icon: <DashboardOutlined />,
    description: '统一 Web 管理控制台首页',
  },
  {
    key: 'menu-devices',
    path: '/admin/devices/list',
    name: '设备接入与管理',
    icon: <DeploymentUnitOutlined />,
    routes: [
      {
        path: '/admin/devices/list',
        name: '设备列表',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/admin/devices/models',
        name: '设备模型管理',
        icon: <BuildOutlined />,
      },
      {
        path: '/admin/devices/gateway',
        name: '设备接入网关',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/admin/devices/monitor',
        name: '实时监控面板',
        icon: <MonitorOutlined />,
      },
      {
        path: '/admin/devices/scenes',
        name: '场景管理',
        icon: <AuditOutlined />,
      },
    ],
  },
  {
    key: 'menu-baas',
    path: '/admin/baas/overview',
    name: 'BaaS服务层',
    icon: <CloudServerOutlined />,
    routes: [
      {
        path: '/admin/baas/overview',
        name: 'BaaS服务总览',
        icon: <CloudServerOutlined />,
      },
      {
        path: '/admin/baas/database',
        name: '云端数据库管理',
        icon: <DatabaseOutlined />,
      },
      {
        path: '/admin/baas/storage',
        name: '对象存储管理',
        icon: <AppstoreOutlined />,
      },
      {
        path: '/admin/baas/scheduler',
        name: '定时任务管理',
        icon: <AuditOutlined />,
      },
      {
        path: '/admin/baas/functions',
        name: '云函数管理',
        icon: <CodeOutlined />,
      },
      {
        path: '/admin/baas/deploy',
        name: '本地部署说明页',
        icon: <DesktopOutlined />,
      },
    ],
  },
  {
    key: 'menu-api',
    path: '/admin/api/overview',
    name: 'API开放平台',
    icon: <ApiOutlined />,
    routes: [
      {
        path: '/admin/api/overview',
        name: 'API平台总览',
        icon: <ApiOutlined />,
      },
      {
        path: '/admin/api/rest',
        name: 'RESTful接口文档',
        icon: <ReadOutlined />,
      },
      {
        path: '/admin/api/websocket',
        name: 'WebSocket接口文档',
        icon: <ReadOutlined />,
      },
      {
        path: '/admin/api/mqtt',
        name: 'MQTT接口文档',
        icon: <ReadOutlined />,
      },
      {
        path: '/admin/api/docs',
        name: 'API文档页',
        icon: <ReadOutlined />,
      },
      {
        path: '/admin/api/debugger',
        name: 'API在线调试工具',
        icon: <ApiOutlined />,
      },
    ],
  },
  {
    key: 'menu-ide',
    path: '/ide/editor',
    name: '应用开发工作台',
    icon: <LaptopOutlined />,
    routes: [
      {
        path: '/ide/components',
        name: 'UI组件库',
        icon: <BuildOutlined />,
      },
      {
        path: '/ide/components/smart-home',
        name: '智能家居专用组件区',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/ide/code-editor',
        name: '代码编辑器',
        icon: <CodeOutlined />,
      },
      {
        path: '/ide/projects/new',
        name: '新建项目向导',
        icon: <AppstoreOutlined />,
      },
      {
        path: '/ide/editor',
        name: '低代码编辑器',
        icon: <LaptopOutlined />,
      },
      {
        path: '/ide/preview',
        name: '实时预览',
        icon: <EyeOutlined />,
      },
      {
        path: '/ide/publish',
        name: '发布与分享',
        icon: <RocketOutlined />,
      },
    ],
  },
  {
    key: 'menu-apps',
    path: '/admin/apps/projects',
    name: '应用管理与发布',
    icon: <AppstoreOutlined />,
    routes: [
      {
        path: '/admin/apps/projects',
        name: '应用项目管理',
        icon: <AppstoreOutlined />,
      },
      {
        path: '/admin/apps/versions',
        name: '版本控制',
        icon: <AuditOutlined />,
      },
      {
        path: '/admin/apps/package',
        name: '应用打包',
        icon: <BuildOutlined />,
      },
      {
        path: '/admin/apps/publish',
        name: '应用发布',
        icon: <CloudServerOutlined />,
      },
      {
        path: '/admin/apps/domain',
        name: '域名分配',
        icon: <ApiOutlined />,
      },
      {
        path: '/admin/apps/share',
        name: '应用分享',
        icon: <ShareAltOutlined />,
      },
    ],
  },
  {
    key: 'menu-screen',
    path: '/screen/dashboard',
    name: '智慧家居数字大屏',
    icon: <MonitorOutlined />,
    routes: [
      {
        path: '/screen/dashboard',
        name: '大屏项目列表',
        icon: <MonitorOutlined />,
      },
    ],
  },
  {
    key: 'menu-developer',
    path: '/admin/developer/sdk',
    name: '开发者工具与资源',
    icon: <ReadOutlined />,
    routes: [
      {
        path: '/admin/developer/sdk',
        name: '多语言SDK',
        icon: <CodeOutlined />,
      },
      {
        path: '/admin/developer/docs',
        name: '开发者文档中心',
        icon: <ReadOutlined />,
      },
      {
        path: '/admin/developer/examples',
        name: '代码示例库',
        icon: <AppstoreOutlined />,
      },
    ],
  },
  {
    key: 'menu-templates',
    path: '/ide/templates',
    name: '应用模板库',
    icon: <AppstoreOutlined />,
    routes: [
      {
        path: '/ide/templates',
        name: '模板列表',
        icon: <AppstoreOutlined />,
      },
      {
        path: '/ide/templates/detail',
        name: '模板详情',
        icon: <ReadOutlined />,
      },
      {
        path: '/ide/templates/import',
        name: '模板一键导入',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/ide/scaffold',
        name: '脚手架工具',
        icon: <BuildOutlined />,
      },
    ],
  },
  {
    key: 'menu-data',
    path: '/admin/data/collection',
    name: '数据服务与分析',
    icon: <DatabaseOutlined />,
    routes: [
      {
        path: '/admin/data/collection',
        name: '数据采集',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/admin/data/timeseries',
        name: '时序数据库',
        icon: <DatabaseOutlined />,
      },
      {
        path: '/admin/data/query',
        name: '数据查询',
        icon: <ApiOutlined />,
      },
      {
        path: '/admin/data/analytics',
        name: '数据统计分析',
        icon: <AppstoreOutlined />,
      },
      {
        path: '/admin/data/visualization',
        name: '数据可视化',
        icon: <MonitorOutlined />,
      },
      {
        path: '/admin/data/export',
        name: '数据导出',
        icon: <BuildOutlined />,
      },
    ],
  },
  {
    key: 'menu-system',
    path: '/admin/system/tenants',
    name: '用户与权限管理',
    icon: <TeamOutlined />,
    routes: [
      {
        path: '/admin/system/tenants',
        name: '多租户管理',
        icon: <TeamOutlined />,
      },
      {
        path: '/admin/system/roles',
        name: '角色权限管理',
        icon: <AuditOutlined />,
      },
      {
        path: '/admin/system/users',
        name: '用户账号管理',
        icon: <TeamOutlined />,
      },
      {
        path: '/admin/system/device-access',
        name: '设备访问权限控制',
        icon: <DeploymentUnitOutlined />,
      },
      {
        path: '/admin/system/audit',
        name: '操作审计日志',
        icon: <AuditOutlined />,
      },
    ],
  },
]

export interface ResolvedMenuItem extends AppMenuItem {
  parentName?: string
}

export function flattenMenuItems(
  items: AppMenuItem[],
  parentName?: string,
): ResolvedMenuItem[] {
  return items.flatMap((item) => {
    const current: ResolvedMenuItem[] = item.path
      ? [
          {
            ...item,
            parentName,
          },
        ]
      : []

    const next = item.routes ? flattenMenuItems(item.routes, item.name) : []

    return [...current, ...next]
  })
}

export function findMenuItemByPath(pathname: string) {
  const flattened = flattenMenuItems(appMenuItems)
  const exactChild = flattened.find(
    (item) => item.path === pathname && item.parentName,
  )

  if (exactChild) {
    return exactChild
  }

  return flattened.find((item) => item.path === pathname)
}

type MenuEntryCandidate = {
  path?: string
  routes?: Array<{ path?: string }>
}

// getMenuEntryPath 负责为一级菜单返回首个可进入页面，避免父子菜单复用同一路径导致 key 冲突。
export function getMenuEntryPath(item: MenuEntryCandidate): string | undefined {
  if (item.routes?.length) {
    return item.routes.find((route) => route.path)?.path
  }

  return item.path
}
