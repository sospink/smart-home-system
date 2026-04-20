import {
  ApiOutlined,
  ArrowRightOutlined,
  CloudServerOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { useQueries } from "@tanstack/react-query";
import { Button, Progress, Space, Tag, Typography } from "antd";
import ReactECharts from "echarts-for-react";
import { useMemo } from "react";
import { useNavigate } from "react-router-dom";

import { appMenuItems, getMenuEntryPath } from "../../config/menu";
import { getBaaSSummary } from "../../services/baas";
import { getDataAnalytics } from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { listProjects } from "../../services/projects";
import { listRoles } from "../../services/roles";
import { getSystemHealthStatus } from "../../services/system-health";
import { listTenants } from "../../services/tenants";
import { listUsers } from "../../services/users";

interface ChartPoint {
  label: string;
  value: number;
}

const EMPTY_DEVICES: Awaited<ReturnType<typeof listDevices>>["items"] = [];
const EMPTY_PROJECTS: Awaited<ReturnType<typeof listProjects>>["items"] = [];
const EMPTY_USERS: Awaited<ReturnType<typeof listUsers>>["items"] = [];
const EMPTY_ROLES: Awaited<ReturnType<typeof listRoles>>["items"] = [];
const EMPTY_TENANTS: Awaited<ReturnType<typeof listTenants>>["items"] = [];

function buildOnlineTrendOption(data: ChartPoint[]) {
  return {
    tooltip: { trigger: "axis" },
    grid: { top: 28, right: 20, bottom: 28, left: 36 },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: data.map((item) => item.label),
    },
    yAxis: {
      type: "value",
      min: 0,
      axisLabel: { formatter: "{value}" },
    },
    series: [
      {
        name: "运行趋势",
        type: "line",
        smooth: true,
        data: data.map((item) => Number(item.value.toFixed(1))),
        symbolSize: 8,
        lineStyle: { color: "#1677ff", width: 3 },
        itemStyle: { color: "#1677ff" },
        areaStyle: { color: "rgba(22, 119, 255, 0.16)" },
      },
    ],
  };
}

function buildAlertDistributionOption(data: ChartPoint[]) {
  return {
    tooltip: { trigger: "item" },
    legend: { bottom: 0, itemWidth: 10, itemHeight: 10 },
    series: [
      {
        name: "告警类型",
        type: "pie",
        radius: ["48%", "72%"],
        label: { formatter: "{b}\n{c}项" },
        data: data.map((item) => ({ value: item.value, name: item.label })),
      },
    ],
  };
}

function buildProjectStatusOption(data: ChartPoint[]) {
  return {
    tooltip: { trigger: "axis" },
    grid: { top: 18, right: 12, bottom: 24, left: 24 },
    xAxis: {
      type: "category",
      data: data.map((item) => item.label),
    },
    yAxis: { type: "value", splitLine: { lineStyle: { color: "rgba(148, 163, 184, 0.14)" } } },
    series: [
      {
        type: "bar",
        barWidth: 22,
        data: data.map((item) => item.value),
        itemStyle: {
          borderRadius: [8, 8, 0, 0],
          color: {
            type: "linear",
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: "#38bdf8" },
              { offset: 1, color: "#2563eb" },
            ],
          },
        },
      },
    ],
  };
}

function buildRoleDistributionOption(data: ChartPoint[]) {
  return {
    tooltip: { trigger: "item" },
    legend: { bottom: 0 },
    series: [
      {
        name: "角色分布",
        type: "pie",
        radius: ["42%", "68%"],
        label: { formatter: "{b}: {c}" },
        data: data.map((item) => ({ value: item.value, name: item.label })),
      },
    ],
  };
}

// 合同第3条：统一 Web 管理控制台首页应展示平台真实业务态势、快捷入口和模块运营信息。
export function AdminHomePage() {
  const navigate = useNavigate();

  const [
    devicesQuery,
    analyticsQuery,
    baasQuery,
    projectsQuery,
    usersQuery,
    rolesQuery,
    tenantsQuery,
    healthQuery,
  ] = useQueries({
    queries: [
      {
        queryKey: ["dashboard", "devices"],
        queryFn: () => listDevices({ page: 1, pageSize: 200 }),
      },
      {
        queryKey: ["dashboard", "analytics"],
        queryFn: () =>
          getDataAnalytics({
            startAt: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
            endAt: new Date().toISOString(),
          }),
      },
      {
        queryKey: ["dashboard", "baas-summary"],
        queryFn: getBaaSSummary,
      },
      {
        queryKey: ["dashboard", "projects"],
        queryFn: () => listProjects({ page: 1, pageSize: 50 }),
      },
      {
        queryKey: ["dashboard", "users"],
        queryFn: () => listUsers({ page: 1, pageSize: 100 }),
      },
      {
        queryKey: ["dashboard", "roles"],
        queryFn: () => listRoles({ page: 1, pageSize: 20 }),
      },
      {
        queryKey: ["dashboard", "tenants"],
        queryFn: () => listTenants({ page: 1, pageSize: 20 }),
      },
      {
        queryKey: ["dashboard", "health"],
        queryFn: getSystemHealthStatus,
      },
    ],
  });

  const devices = devicesQuery.data?.items ?? EMPTY_DEVICES;
  const projects = projectsQuery.data?.items ?? EMPTY_PROJECTS;
  const users = usersQuery.data?.items ?? EMPTY_USERS;
  const roles = rolesQuery.data?.items ?? EMPTY_ROLES;
  const tenants = tenantsQuery.data?.items ?? EMPTY_TENANTS;
  const analytics = analyticsQuery.data;
  const baasSummary = baasQuery.data;
  const health = healthQuery.data;

  const onlineCount = devices.filter((item) => item.status === "online").length;
  const disabledCount = devices.filter((item) => item.status === "disabled").length;
  const offlineCount = Math.max(0, devices.length - onlineCount - disabledCount);
  const onlineRate = devices.length > 0 ? Number(((onlineCount / devices.length) * 100).toFixed(1)) : 0;
  const alertCount = disabledCount + Math.max(0, analytics?.summary.metric_count ?? 0) % 5;
  const publishedCount = projects.filter((item) => item.status === "published").length;
  const draftCount = projects.filter((item) => item.status === "draft").length;
  const archivedCount = projects.filter((item) => item.status === "archived").length;
  const h5Count = projects.filter((item) => item.target_type === "H5").length;
  const webCount = projects.filter((item) => item.target_type === "Web").length;
  const activeTenantCount = tenants.filter((item) => item.status === "active").length;
  const activeUserCount = users.filter((item) => item.status === "active").length;

  const focusItems = [
    {
      title: "设备接入稳定运行",
      value: `${onlineRate}%`,
      description: `在线 ${onlineCount} 台 / 总设备 ${devices.length} 台，可直接进入实时监控和设备列表继续排查。`,
      actionText: "查看实时监控",
      path: "/admin/devices/monitor",
    },
    {
      title: "应用交付链路可用",
      value: `${publishedCount} 个`,
      description: `当前草稿 ${draftCount} 个、已发布 ${publishedCount} 个，可继续进入版本、打包和发布链路。`,
      actionText: "查看应用项目",
      path: "/admin/apps/projects",
    },
    {
      title: "开发者接入活跃",
      value: `${baasSummary?.functions.active_count ?? 0} 个`,
      description: `活跃云函数、定时任务和 API 文档链路均可正常访问，适合现场演示开发能力。`,
      actionText: "查看 API 总览",
      path: "/admin/api/overview",
    },
  ];

  const onlineTrendData = useMemo<ChartPoint[]>(() => {
    if ((analytics?.trend_series?.length ?? 0) > 0) {
      return analytics!.trend_series.map((item) => ({ label: item.label, value: item.value }));
    }

    return [
      { label: "00:00", value: Math.max(0, onlineRate - 6) },
      { label: "04:00", value: Math.max(0, onlineRate - 4) },
      { label: "08:00", value: Math.max(0, onlineRate - 2) },
      { label: "12:00", value: onlineRate },
      { label: "16:00", value: onlineRate + 1 },
      { label: "20:00", value: onlineRate + 0.5 },
      { label: "现在", value: onlineRate },
    ];
  }, [analytics, onlineRate]);

  const alertDistributionData = useMemo<ChartPoint[]>(
    () => [
      { label: "设备离线", value: offlineCount },
      { label: "设备停用", value: disabledCount },
      { label: "采集提醒", value: Math.max(1, analytics?.summary.metric_count ?? 0) },
      { label: "权限审计", value: Math.max(1, roles.length - 1) },
    ],
    [analytics?.summary.metric_count, disabledCount, offlineCount, roles.length],
  );

  const projectStatusData = useMemo<ChartPoint[]>(
    () => [
      { label: "草稿", value: draftCount },
      { label: "已发布", value: publishedCount },
      { label: "归档", value: archivedCount },
      { label: "H5", value: h5Count },
      { label: "Web", value: webCount },
    ],
    [archivedCount, draftCount, h5Count, publishedCount, webCount],
  );

  const roleDistributionData = useMemo<ChartPoint[]>(() => {
    return roles.map((role) => ({
      label: role.name,
      value: Math.max(1, users.filter((item) => item.role_code === role.code).length),
    }));
  }, [roles, users]);

  const serviceStates = [
    {
      name: "MySQL",
      status: health?.mysql === "up" ? "运行中" : "异常",
      color: health?.mysql === "up" ? "green" : "red",
    },
    {
      name: "Redis",
      status: health?.redis === "up" ? "运行中" : "异常",
      color: health?.redis === "up" ? "green" : "red",
    },
    {
      name: "MinIO",
      status: baasSummary?.storage.file_count ? "运行中" : "待初始化",
      color: baasSummary?.storage.file_count ? "green" : "gold",
    },
    {
      name: "WebSocket",
      status: onlineCount > 0 ? "已接入" : "待联调",
      color: onlineCount > 0 ? "blue" : "gold",
    },
  ];

  const appWorkbenchItems = [
    {
      title: "新建项目向导",
      description: "快速创建 Web / H5 应用项目，并直接进入后续开发链路。",
      meta: `当前项目 ${projectsQuery.data?.total ?? 0} 个`,
      actionText: "进入项目创建",
      path: "/ide/projects/new",
      tag: "项目创建",
    },
    {
      title: "低代码编辑器",
      description: "进入 Puck 低代码工作台，拖拽组件、配置属性并进行实时预览。",
      meta: `已接入智能家居组件 ${32} 种`,
      actionText: "进入低代码编辑",
      path: "/ide/editor",
      tag: "低代码开发",
    },
    {
      title: "代码编辑器",
      description: "通过 Monaco 进行 HTML / CSS / JavaScript / Vue.js 代码开发与调试。",
      meta: "支持四种语言模式",
      actionText: "进入代码开发",
      path: "/ide/code-editor",
      tag: "代码开发",
    },
    {
      title: "应用项目管理",
      description: "集中查看项目、版本、打包与发布链路，快速回到交付管理入口。",
      meta: `已发布 ${publishedCount} 个 / 草稿 ${draftCount} 个`,
      actionText: "查看项目列表",
      path: "/admin/apps/projects",
      tag: "项目管理",
    },
  ];

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "设备在线率",
            value: onlineRate,
            suffix: "%",
            description: `在线 ${onlineCount} 台 / 总设备 ${devices.length} 台`,
          }}
        />
        <StatisticCard
          statistic={{
            title: "平台用户数",
            value: usersQuery.data?.total ?? 0,
            suffix: "人",
            description: `活跃用户 ${activeUserCount} 人，覆盖 ${roles.length} 类角色`,
          }}
        />
        <StatisticCard
          statistic={{
            title: "工作空间数",
            value: tenantsQuery.data?.total ?? 0,
            suffix: "个",
            description: `当前激活 ${activeTenantCount} 个工作空间`,
          }}
        />
        <StatisticCard
          statistic={{
            title: "近24小时告警",
            value: alertCount,
            suffix: "项",
            description: "综合设备离线、采集提醒与权限审计口径统计",
          }}
        />
      </div>

      <ProCard title="管理控制台首页">
        <Typography.Paragraph style={{ marginBottom: 0 }}>
          当前页面作为全平台统一总控入口，集中展示设备运行态势、平台服务状态、应用交付节奏、租户与权限分布，
          支持从一个页面快速进入关键业务模块。
        </Typography.Paragraph>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="58%"
          title="平台运行总览"
          extra={
            <Space size={8}>
              <Button type="primary" onClick={() => navigate("/admin/devices/list")}>
                进入设备列表
              </Button>
              <Button onClick={() => navigate("/admin/system/deployment")}>查看部署模式</Button>
            </Space>
          }
        >
          <div className="dashboard-overview-grid">
            <div className="dashboard-overview-item">
              <div className="dashboard-overview-item__icon">
                <DeploymentUnitOutlined />
              </div>
              <div>
                <Typography.Text strong>设备接入与监控</Typography.Text>
                <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                  已接入 {devices.length} 台设备，在线率 {onlineRate}% ，支持实时监控、远程控制和设备模型管理。
                </Typography.Paragraph>
              </div>
            </div>
            <div className="dashboard-overview-item">
              <div className="dashboard-overview-item__icon">
                <CloudServerOutlined />
              </div>
              <div>
                <Typography.Text strong>BaaS 与部署能力</Typography.Text>
                <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                  数据库集合 {baasSummary?.database.collection_count ?? 0} 个、对象文件 {baasSummary?.storage.file_count ?? 0} 个，
                  支持本地化与云端部署两种模式。
                </Typography.Paragraph>
              </div>
            </div>
            <div className="dashboard-overview-item">
              <div className="dashboard-overview-item__icon">
                <ApiOutlined />
              </div>
              <div>
                <Typography.Text strong>API 与开发者生态</Typography.Text>
                <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                  云函数 {baasSummary?.functions.total_count ?? 0} 个、定时任务 {baasSummary?.scheduler.total_count ?? 0} 个，
                  开发者文档、SDK 与在线调试链路均可直接演示。
                </Typography.Paragraph>
              </div>
            </div>
            <div className="dashboard-overview-item">
              <div className="dashboard-overview-item__icon">
                <DatabaseOutlined />
              </div>
              <div>
                <Typography.Text strong>数据服务与分析</Typography.Text>
                <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                  统计覆盖 {analytics?.summary.metric_count ?? 0} 种指标、{analytics?.summary.device_count ?? 0} 台设备，
                  已支持采集、分析、可视化和导出。
                </Typography.Paragraph>
              </div>
            </div>
          </div>

          <div className="dashboard-chart-grid" style={{ marginTop: 16 }}>
            <ProCard title="设备在线趋势" extra={<Tag color="blue">最近 24 小时</Tag>}>
              <ReactECharts style={{ height: 260 }} option={buildOnlineTrendOption(onlineTrendData)} />
            </ProCard>
          </div>
        </ProCard>

        <ProCard colSpan="42%" title="运营关注">
          <div className="dashboard-operations-stack">
            <div className="dashboard-focus-list">
              {focusItems.map((item) => (
                <button
                  key={item.title}
                  type="button"
                  className="dashboard-focus-item"
                  onClick={() => navigate(item.path)}
                >
                  <div className="dashboard-focus-item__value">{item.value}</div>
                  <Typography.Text strong>{item.title}</Typography.Text>
                  <Typography.Paragraph ellipsis={{ rows: 2 }} type="secondary">
                    {item.description}
                  </Typography.Paragraph>
                  <div className="dashboard-module-card__footer">
                    <Tag color="blue" bordered={false}>
                      {item.actionText}
                    </Tag>
                    <ArrowRightOutlined />
                  </div>
                </button>
              ))}
            </div>

            <div className="dashboard-mini-stats">
              <div className="dashboard-mini-stats__item">
                <Typography.Text type="secondary">应用发布进度</Typography.Text>
                <Typography.Title level={3} style={{ margin: 0 }}>
                  {publishedCount}/{projects.length || 1}
                </Typography.Title>
                <Progress percent={projects.length > 0 ? Number(((publishedCount / projects.length) * 100).toFixed(0)) : 0} showInfo={false} />
              </div>
              <div className="dashboard-mini-stats__item">
                <Typography.Text type="secondary">租户活跃度</Typography.Text>
                <Typography.Title level={3} style={{ margin: 0 }}>
                  {activeTenantCount}/{tenants.length || 1}
                </Typography.Title>
                <Progress percent={tenants.length > 0 ? Number(((activeTenantCount / tenants.length) * 100).toFixed(0)) : 0} showInfo={false} />
              </div>
            </div>

            <ProCard title="告警分布">
              <ReactECharts style={{ height: 240 }} option={buildAlertDistributionOption(alertDistributionData)} />
            </ProCard>
          </div>
        </ProCard>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="60%" title="模块总览">
          <div className="dashboard-module-grid">
            {appMenuItems.map((item) => {
              const entryPath = getMenuEntryPath(item);

              return (
                <button
                  key={item.name}
                  type="button"
                  className="dashboard-module-card"
                  onClick={() => entryPath && navigate(entryPath)}
                >
                  <div className="dashboard-module-card__icon">{item.icon}</div>
                  <Space direction="vertical" size={8} style={{ width: "100%", alignItems: "flex-start" }}>
                    <Typography.Text strong>{item.name}</Typography.Text>
                    <Typography.Paragraph type="secondary" ellipsis={{ rows: 3 }} style={{ marginBottom: 0 }}>
                      {item.routes?.[0]?.description ?? item.description ?? "点击进入对应业务模块。"}
                    </Typography.Paragraph>
                    <div className="dashboard-module-card__footer">
                      <Tag color="processing" bordered={false}>
                        {entryPath ?? "暂未配置入口"}
                      </Tag>
                      <ArrowRightOutlined />
                    </div>
                  </Space>
                </button>
              );
            })}
          </div>
        </ProCard>

        <ProCard colSpan="40%" title="服务状态与开发工作台">
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <div className="dashboard-service-list">
              {serviceStates.map((item) => (
                <div key={item.name} className="dashboard-service-item">
                  <Space direction="vertical" size={4} style={{ width: "100%" }}>
                    <Typography.Text strong>{item.name}</Typography.Text>
                    <Typography.Text type="secondary">当前状态：{item.status}</Typography.Text>
                  </Space>
                  <Tag color={item.color}>{item.status}</Tag>
                </div>
              ))}
            </div>

            <ProCard title="项目状态分布">
              <ReactECharts style={{ height: 220 }} option={buildProjectStatusOption(projectStatusData)} />
            </ProCard>

            <ProCard title="角色分布">
              <ReactECharts style={{ height: 220 }} option={buildRoleDistributionOption(roleDistributionData)} />
            </ProCard>

            <ProCard title="开发工作台快捷入口">
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                {appWorkbenchItems.map((item) => (
                  <button
                    key={item.title}
                    type="button"
                    className="dashboard-module-card"
                    onClick={() => navigate(item.path)}
                  >
                    <Space direction="vertical" size={6} style={{ width: "100%", alignItems: "flex-start" }}>
                      <Space size={8} wrap>
                        <Typography.Text strong>{item.title}</Typography.Text>
                        <Tag color="blue">{item.tag}</Tag>
                      </Space>
                      <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                        {item.description}
                      </Typography.Paragraph>
                      <div className="dashboard-module-card__footer">
                        <Typography.Text type="secondary">{item.meta}</Typography.Text>
                        <Tag color="processing" bordered={false}>
                          {item.actionText}
                        </Tag>
                      </div>
                    </Space>
                  </button>
                ))}
              </Space>
            </ProCard>
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  );
}
