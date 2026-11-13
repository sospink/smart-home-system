import {
  ArrowRightOutlined,
  CheckCircleOutlined,
  CloudServerOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
  ExclamationCircleOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { useQueries } from "@tanstack/react-query";
import { Alert, Badge, Button, Empty, Progress, Space, Tag, Typography } from "antd";
import { BarChart, LineChart } from "echarts/charts";
import { GridComponent, TooltipComponent } from "echarts/components";
import { useMemo, useSyncExternalStore } from "react";
import { useNavigate } from "react-router-dom";

import { EChartsCore, echarts } from "../../components/common/echarts-core";
import { appMenuItems, getMenuEntryPath } from "../../config/menu";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getBaaSSummary } from "../../services/baas";
import { getDataAnalytics } from "../../services/data-services";
import { getDashboardSummary } from "../../services/dashboard";
import { getSystemHealthStatus } from "../../services/system-health";
import { useAuthStore } from "../../stores/auth-store";

interface ChartPoint {
  label: string;
  value: number;
}

echarts.use([BarChart, GridComponent, LineChart, TooltipComponent]);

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
          borderRadius: [4, 4, 0, 0],
          color: "#1677ff",
        },
      },
    ],
  };
}

// 合同第3条：统一 Web 管理控制台首页应展示平台真实业务态势、快捷入口和模块运营信息。
export function AdminHomePage() {
  const navigate = useNavigate();
  const user = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const [
    summaryQuery,
    analyticsQuery,
    baasQuery,
    healthQuery,
  ] = useQueries({
    queries: [
      {
        queryKey: ["dashboard", "summary"],
        queryFn: getDashboardSummary,
        enabled: platformReachable,
      },
      {
        queryKey: ["dashboard", "analytics", "home-assistant", "switch-state"],
        queryFn: () =>
          getDataAnalytics({
            startAt: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
            endAt: new Date().toISOString(),
            sourceType: "home-assistant",
            metricType: "switch_state",
          }),
        enabled: platformReachable,
      },
      {
        queryKey: ["dashboard", "baas-summary"],
        queryFn: getBaaSSummary,
        enabled: platformReachable,
      },
      {
        queryKey: ["dashboard", "health"],
        queryFn: getSystemHealthStatus,
        enabled: platformReachable,
      },
    ],
  });

  const summary = platformReachable ? summaryQuery.data : undefined;
  const analytics = platformReachable ? analyticsQuery.data : undefined;
  const baasSummary = platformReachable ? baasQuery.data : undefined;
  const health = platformReachable ? healthQuery.data : undefined;
  const summaryUnavailable = !platformReachable || summaryQuery.isError;
  const analyticsUnavailable = !platformReachable || analyticsQuery.isError;
  const baasUnavailable = !platformReachable || baasQuery.isError;

  const realHardwareCount = summary?.devices.real_hardware_count ?? 0;
  const readOnlyEntityCount = summary?.devices.read_only_entity_count ?? 0;
  const deviceAccessRestricted = summary?.devices.access_restricted ?? false;
  const deviceScopeEmpty = deviceAccessRestricted && realHardwareCount === 0 && readOnlyEntityCount === 0;
  const onlineHardwareCount = summary?.devices.online_real_hardware_count ?? 0;
  const deviceSnapshotFresh = summary?.devices.snapshot_fresh ?? false;
  const onlineHardwareRate = realHardwareCount > 0
    ? Number(((onlineHardwareCount / realHardwareCount) * 100).toFixed(1))
    : 0;
  const latestDeviceStatusAt = summary?.devices.latest_status_at
    ? new Date(summary.devices.latest_status_at).toLocaleString("zh-CN", { hour12: false })
    : "暂无同步时间";
  const deviceSnapshotDescription = deviceSnapshotFresh
    ? `最近同步在线 ${onlineHardwareCount} 台，来源 Home Assistant`
    : `历史快照记录 ${onlineHardwareCount} 台为在线，当前状态未知`;
  const projectCount = summary?.projects.total ?? 0;
  const publishedCount = summary?.projects.published_count ?? 0;
  const draftCount = summary?.projects.draft_count ?? 0;
  const archivedCount = summary?.projects.archived_count ?? 0;
  const h5Count = summary?.projects.h5_count ?? 0;
  const webCount = summary?.projects.web_count ?? 0;
  const userCount = summary?.users.total ?? 0;
  const activeUserCount = summary?.users.active_count ?? 0;
  const healthProbeAvailable = platformReachable && !healthQuery.isError && Boolean(health);
  const serviceStates = [
    {
      name: "MySQL",
      status: !healthProbeAvailable ? "未知" : health?.mysql === "up" ? "运行中" : "异常",
      badgeStatus: !healthProbeAvailable ? "default" : health?.mysql === "up" ? "success" : "error",
    },
    {
      name: "Redis",
      status: !healthProbeAvailable ? "未知" : health?.redis === "up" ? "运行中" : "异常",
      badgeStatus: !healthProbeAvailable ? "default" : health?.redis === "up" ? "success" : "error",
    },
  ] as const;

  const focusItems = [
    {
      title: "真实设备接入",
      value: summaryUnavailable || deviceScopeEmpty ? "-" : `${realHardwareCount} 台`,
      description: summaryUnavailable
        ? "真实设备摘要暂时不可用。"
        : deviceScopeEmpty
          ? "当前账号暂无设备访问范围。"
          : deviceAccessRestricted
            ? `当前账号可访问 ${realHardwareCount} 台可控硬件和 ${readOnlyEntityCount} 条只读实体。`
		  : `现场接入 ${realHardwareCount} 台可控硬件，另有 ${readOnlyEntityCount} 条只读实体。`,
      actionText: "查看真实设备",
      path: "/admin/devices/list?source=real",
    },
    {
      title: "应用交付",
      value: summaryUnavailable ? "-" : `${publishedCount} 个`,
      description: summaryUnavailable
        ? "应用项目摘要暂时不可用。"
        : `当前草稿 ${draftCount} 个、已发布 ${publishedCount} 个、归档 ${archivedCount} 个。`,
      actionText: "查看应用项目",
      path: "/admin/apps/projects",
    },
    {
      title: "BaaS 运行资源",
      value: baasUnavailable ? "-" : `${baasSummary?.functions.active_count ?? 0} 个`,
      description: baasUnavailable
        ? "BaaS 资源摘要暂时不可用。"
        : `活跃云函数 ${baasSummary?.functions.active_count ?? 0} 个，启用定时任务 ${baasSummary?.scheduler.active_count ?? 0} 个。`,
      actionText: "查看 BaaS 服务",
      path: "/admin/baas/overview",
    },
  ];

  const telemetryTrendData = useMemo<ChartPoint[]>(
    () => (analytics?.trend_series ?? []).map((item) => ({ label: item.label, value: item.value })),
    [analytics?.trend_series],
  );

  const projectStatusData = useMemo<ChartPoint[]>(
    () => [
      { label: "草稿", value: draftCount },
      { label: "已发布", value: publishedCount },
      { label: "归档", value: archivedCount },
    ],
    [archivedCount, draftCount, publishedCount],
  );

  const dashboardQueries = [summaryQuery, analyticsQuery, baasQuery, healthQuery];
  const failedQueryCount = dashboardQueries.filter((query) => query.isError).length;
  const reloading = dashboardQueries.some((query) => query.isFetching);
  const contractModuleItems = appMenuItems.filter((item) => item.key !== "menu-dashboard");

  const reloadDashboard = () => {
    void Promise.all(dashboardQueries.map((query) => query.refetch()));
  };

  return (
    <Space className="dashboard-page" direction="vertical" size={16} style={{ width: "100%" }}>
      {failedQueryCount > 0 ? (
        <Alert
          showIcon
          type="warning"
          message={`${failedQueryCount} 项首页数据暂时不可用`}
          description="其余区域仍展示已成功返回的真实数据，可进入对应模块查看详细错误。"
          action={<Button size="small" loading={reloading} onClick={reloadDashboard}>重新加载</Button>}
        />
      ) : null}

      <div className="dashboard-stat-grid">
        <StatisticCard
          loading={summaryQuery.isLoading}
          statistic={{
            title: "真实可控硬件",
            value: summaryUnavailable || deviceScopeEmpty ? "-" : realHardwareCount,
            suffix: summaryUnavailable || deviceScopeEmpty ? undefined : "台",
            description: summaryUnavailable
              ? "设备摘要暂时不可用"
              : deviceScopeEmpty
                ? "当前账号暂无设备访问范围"
                : deviceAccessRestricted
                  ? deviceSnapshotFresh
                    ? `当前账号范围内最近同步在线 ${onlineHardwareCount} 台`
                    : `当前账号范围内历史快照在线 ${onlineHardwareCount} 台`
                  : deviceSnapshotDescription,
          }}
        />
        <StatisticCard
          loading={summaryQuery.isLoading}
          statistic={{
			title: "只读实体",
            value: summaryUnavailable || deviceScopeEmpty ? "-" : readOnlyEntityCount,
            suffix: summaryUnavailable || deviceScopeEmpty ? undefined : "条",
            description: summaryUnavailable
              ? "设备摘要暂时不可用"
              : deviceScopeEmpty
                ? "当前账号暂无设备访问范围"
                : "用于状态与诊断数据读取，不提供控制操作",
          }}
        />
        <StatisticCard
          loading={summaryQuery.isLoading}
          statistic={{
            title: "应用项目",
            value: summaryUnavailable ? "-" : projectCount,
            suffix: summaryUnavailable ? undefined : "个",
            description: summaryUnavailable
              ? "应用项目摘要暂时不可用"
              : `已发布 ${publishedCount} 个，草稿 ${draftCount} 个`,
          }}
        />
        <StatisticCard
          loading={summaryQuery.isLoading}
          statistic={{
            title: "当前工作空间用户",
            value: summaryUnavailable ? "-" : userCount,
            suffix: summaryUnavailable ? undefined : "人",
            description: summaryUnavailable
              ? "用户摘要暂时不可用"
              : `${user?.workspace_name ?? "当前工作空间"}，活跃 ${activeUserCount} 人`,
          }}
        />
      </div>

      <ProCard className="dashboard-data-panel" split="vertical">
        <ProCard
          colSpan="64%"
          title="平台运行数据"
          extra={
            <Space size={8}>
              <Button type="primary" onClick={() => navigate("/admin/devices/list?source=real")}>
                查看真实设备
              </Button>
              <Button onClick={() => navigate("/admin/devices/gateway")}>查看接入网关</Button>
            </Space>
          }
        >
          <div className="dashboard-runtime-grid">
            <section className="dashboard-runtime-item">
              <div className="dashboard-runtime-item__header">
                <Space size={8}>
                  <DeploymentUnitOutlined />
                  <Typography.Text strong>真实设备最近同步状态</Typography.Text>
                </Space>
                <Tag color={summaryUnavailable || !deviceSnapshotFresh ? "default" : onlineHardwareCount === realHardwareCount && realHardwareCount > 0 ? "success" : "warning"}>
                  {summaryUnavailable
                    ? "待获取"
                    : realHardwareCount === 0
                      ? (deviceAccessRestricted ? "无权限" : "未接入")
                      : deviceSnapshotFresh
                        ? `${onlineHardwareRate}%`
                        : "历史快照"}
                </Tag>
              </div>
              {!summaryUnavailable && deviceSnapshotFresh ? (
                <Progress
                  percent={onlineHardwareRate}
                  showInfo={false}
                  status={deviceSnapshotFresh && realHardwareCount > 0 && onlineHardwareCount < realHardwareCount ? "exception" : "normal"}
                  strokeColor={deviceSnapshotFresh ? undefined : "#98a2b3"}
                />
              ) : null}
              <Typography.Text type="secondary">
                {summaryUnavailable
                  ? "真实设备最近同步状态暂时不可用"
                  : realHardwareCount > 0
                  ? deviceSnapshotFresh
                    ? `${onlineHardwareCount} 台最近同步在线 / ${realHardwareCount} 台真实可控硬件 · ${latestDeviceStatusAt}`
                    : `${onlineHardwareCount} 台历史快照记录为在线 / ${realHardwareCount} 台真实可控硬件 · ${latestDeviceStatusAt} · 当前状态未知`
                  : deviceAccessRestricted
                    ? "当前账号暂无可见的真实可控硬件"
                    : "当前工作空间尚未发现真实可控硬件"}
              </Typography.Text>
            </section>

            <section className="dashboard-runtime-item">
              <div className="dashboard-runtime-item__header">
                <Space size={8}>
                  {health?.mysql === "up" && health?.redis === "up"
                    ? <CheckCircleOutlined />
                    : <ExclamationCircleOutlined />}
                  <Typography.Text strong>核心依赖健康度</Typography.Text>
                </Space>
                <Typography.Text type="secondary">
                  {health?.time ? new Date(health.time).toLocaleTimeString("zh-CN", { hour12: false }) : "待检查"}
                </Typography.Text>
              </div>
              <div className="dashboard-service-statuses">
                {serviceStates.map((item) => (
                  <Badge key={item.name} status={item.badgeStatus} text={`${item.name} ${item.status}`} />
                ))}
              </div>
              <Typography.Text type="secondary">状态来自后端健康检查，不使用业务数据推断。</Typography.Text>
            </section>

            <section className="dashboard-runtime-item">
              <div className="dashboard-runtime-item__header">
                <Space size={8}>
                  <CloudServerOutlined />
                  <Typography.Text strong>BaaS 资源</Typography.Text>
                </Space>
              </div>
              {baasUnavailable ? (
                <Typography.Text type="secondary">BaaS 资源摘要暂时不可用</Typography.Text>
              ) : (
                <>
                  <div className="dashboard-inline-metrics">
                    <span>集合 <strong>{baasSummary?.database.collection_count ?? 0}</strong></span>
                    <span>对象 <strong>{baasSummary?.storage.file_count ?? 0}</strong></span>
                    <span>云函数 <strong>{baasSummary?.functions.total_count ?? 0}</strong></span>
                    <span>定时任务 <strong>{baasSummary?.scheduler.total_count ?? 0}</strong></span>
                  </div>
                  <Typography.Text type="secondary">数量来自当前工作空间持久化资源。</Typography.Text>
                </>
              )}
            </section>

            <section className="dashboard-runtime-item">
              <div className="dashboard-runtime-item__header">
                <Space size={8}>
                  <DatabaseOutlined />
                  <Typography.Text strong>真实遥测数据</Typography.Text>
                </Space>
              </div>
              {analyticsUnavailable ? (
                <Typography.Text type="secondary">真实遥测摘要暂时不可用</Typography.Text>
              ) : (
                <>
                  <div className="dashboard-inline-metrics">
                    <span>数据点 <strong>{analytics?.summary.count ?? 0}</strong></span>
                    <span>设备 <strong>{analytics?.summary.device_count ?? 0}</strong></span>
                    <span>指标 <strong>{analytics?.summary.metric_count ?? 0}</strong></span>
                  </div>
                  <Typography.Text type="secondary">仅统计近 24 小时 Home Assistant 来源。</Typography.Text>
                </>
              )}
            </section>
          </div>

          <div className="dashboard-telemetry-panel">
            <div className="dashboard-section-header">
              <Typography.Text strong>Home Assistant 开关状态趋势</Typography.Text>
              <Tag>近 24 小时</Tag>
            </div>
            {analyticsUnavailable ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="遥测趋势加载失败，请重新加载" />
            ) : telemetryTrendData.length > 0 ? (
              <EChartsCore style={{ height: 210 }} option={buildOnlineTrendOption(telemetryTrendData)} />
            ) : (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="近 24 小时暂无真实遥测数据" />
            )}
          </div>
        </ProCard>

        <ProCard colSpan="36%" title="业务概况">
          <div className="dashboard-focus-list">
            {focusItems.map((item) => (
              <button
                key={item.title}
                type="button"
                className="dashboard-focus-item"
                onClick={() => navigate(item.path)}
              >
                <div className="dashboard-focus-item__content">
                  <div className="dashboard-focus-item__value">{item.value}</div>
                  <div className="dashboard-focus-item__text">
                    <Typography.Text strong>{item.title}</Typography.Text>
                    <Typography.Text type="secondary" ellipsis title={item.description}>{item.description}</Typography.Text>
                  </div>
                </div>
                <Space size={4}>
                  <Typography.Text type="secondary">{item.actionText}</Typography.Text>
                  <ArrowRightOutlined />
                </Space>
              </button>
            ))}
          </div>

          <div className="dashboard-project-panel">
            <div className="dashboard-section-header">
              <Typography.Text strong>应用项目状态</Typography.Text>
              <Typography.Text type="secondary">
                {summaryUnavailable ? "暂不可用" : `共 ${projectCount} 个 · H5 ${h5Count} · Web ${webCount}`}
              </Typography.Text>
            </div>
            {summaryUnavailable ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="应用项目状态加载失败，请重新加载" />
            ) : projectCount > 0 ? (
              <EChartsCore style={{ height: 210 }} option={buildProjectStatusOption(projectStatusData)} />
            ) : (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前工作空间暂无应用项目" />
            )}
          </div>
        </ProCard>
      </ProCard>

      <ProCard
        title="功能模块"
        extra={<Typography.Text type="secondary">合同约定 {contractModuleItems.length} 个模块</Typography.Text>}
      >
        <div className="dashboard-module-grid">
          {contractModuleItems.map((item) => {
            const entryPath = getMenuEntryPath(item);

            return (
              <button
                key={item.name}
                type="button"
                className="dashboard-module-card"
                onClick={() => entryPath && navigate(entryPath)}
              >
                <div className="dashboard-module-card__icon">{item.icon}</div>
                <div className="dashboard-module-card__content">
                  <Typography.Text strong ellipsis title={item.name}>{item.name}</Typography.Text>
                  <Typography.Text type="secondary">{item.routes?.length ?? 1} 个功能入口</Typography.Text>
                </div>
                <ArrowRightOutlined className="dashboard-module-card__arrow" />
              </button>
            );
          })}
        </div>
      </ProCard>
    </Space>
  );
}
