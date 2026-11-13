import {
  ProCard,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Empty, Space, Tag } from "antd";
import {
  BarChart,
  FunnelChart,
  GaugeChart,
  HeatmapChart,
  LineChart,
  PieChart,
  RadarChart,
  ScatterChart,
  TreemapChart,
} from "echarts/charts";
import { GridComponent, RadarComponent, VisualMapComponent } from "echarts/components";
import { useSyncExternalStore } from "react";

import { EChartsCore, echarts } from "../../components/common/echarts-core";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getVisualizationCatalog } from "../../services/data-services";

echarts.use([
  BarChart,
  FunnelChart,
  GaugeChart,
  GridComponent,
  HeatmapChart,
  LineChart,
  PieChart,
  RadarChart,
  RadarComponent,
  ScatterChart,
  TreemapChart,
  VisualMapComponent,
]);

function buildChartOption(key: string, series: { label: string; value: number }[]) {
  const categories = series.map((item) => item.label);
  const values = series.map((item) => item.value);

  switch (key) {
    case "line":
    case "area":
      return {
        xAxis: { type: "category", data: categories },
        yAxis: { type: "value" },
        series: [{ type: "line", data: values, smooth: true, areaStyle: key === "area" ? {} : undefined }],
      };
    case "bar":
      return { xAxis: { type: "category", data: categories }, yAxis: { type: "value" }, series: [{ type: "bar", data: values }] };
    case "pie":
      return { series: [{ type: "pie", radius: "68%", data: series.map((item) => ({ name: item.label, value: item.value })) }] };
    case "gauge":
      return { series: [{ type: "gauge", progress: { show: true }, detail: { formatter: "{value}" }, data: [{ value: values[0] ?? 0, name: categories[0] ?? "最新值" }] }] };
    case "radar":
      return {
        radar: { indicator: series.map((item) => ({ name: item.label, max: 100 })) },
        series: [{ type: "radar", data: [{ value: values }] }],
      };
    case "scatter":
      return {
        xAxis: {},
        yAxis: {},
        series: [{ type: "scatter", data: series.map((item, index) => [index + 1, item.value]) }],
      };
    case "heatmap":
      return {
        xAxis: { type: "category", data: categories },
        yAxis: { type: "category", data: ["采集热度"] },
        visualMap: { min: 0, max: Math.max(...values, 100), show: false },
        series: [{ type: "heatmap", data: values.map((value, index) => [index, 0, value]) }],
      };
    case "funnel":
      return { series: [{ type: "funnel", data: series.map((item) => ({ name: item.label, value: item.value })) }] };
    case "treemap":
      return { series: [{ type: "treemap", data: series.map((item) => ({ name: item.label, value: item.value })) }] };
    default:
      return { xAxis: { type: "category", data: categories }, yAxis: { type: "value" }, series: [{ type: "bar", data: values }] };
  }
}

// 合同第51条：数据可视化页必须直接展示不少于 10 种图表类型。
export function DataVisualizationPage() {
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const catalogQuery = useQuery({
    queryKey: ["data-visualization-catalog"],
    queryFn: getVisualizationCatalog,
    enabled: platformReachable,
  });

  const catalogUnavailable = !platformReachable || catalogQuery.isError;
  const catalog = catalogUnavailable ? undefined : catalogQuery.data;
  const hasRealData = Boolean(catalog?.data_point_count);
  const latestReportedAt = catalog?.latest_reported_at
    ? new Date(catalog.latest_reported_at).toLocaleString("zh-CN")
    : "暂无上报";

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "图表类型总数", value: catalog?.chart_count ?? "-", suffix: "种" }} />
        <StatisticCard statistic={{ title: "真实数据点", value: catalog?.data_point_count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "真实数据设备", value: catalog?.device_count ?? "-", suffix: "台" }} />
        <StatisticCard statistic={{ title: "最近上报", value: catalogUnavailable ? "-" : latestReportedAt, valueStyle: { fontSize: 16, whiteSpace: "nowrap" } }} />
      </div>

      {catalogQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="数据可视化目录加载失败"
          description={getRequestErrorDescription(catalogQuery.error, "当前无法读取图表目录和真实遥测数据，请稍后重试。")}
          action={<Button onClick={() => void catalogQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {!catalog ? (
        <ProCard>
          <Empty description={catalogUnavailable ? "平台服务暂不可达，正在等待自动恢复" : catalogQuery.isLoading ? "图表目录加载中" : "当前未获取到图表目录数据"} />
        </ProCard>
      ) : (
        <div className="visualization-chart-grid">
          {catalog.charts.map((chart) => (
            <ProCard key={chart.key} title={chart.name} extra={<Tag>{hasRealData ? "真实遥测" : "等待数据"}</Tag>}>
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <span className="card-secondary-text">{chart.description}</span>
                {chart.series.length > 0 ? (
                  <EChartsCore style={{ height: 240 }} option={buildChartOption(chart.key, chart.series)} />
                ) : (
                  <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前工作空间暂无真实遥测" />
                )}
              </Space>
            </ProCard>
          ))}
        </div>
      )}
    </Space>
  );
}
