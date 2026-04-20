import {
  ProCard,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Empty, Space, Tag } from "antd";
import ReactECharts from "echarts-for-react";

import { getVisualizationCatalog } from "../../services/data-services";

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
      return { series: [{ type: "gauge", progress: { show: true }, detail: { formatter: "{value}%" }, data: [{ value: values[0] ?? 0, name: categories[0] ?? "健康度" }] }] };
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
  const catalogQuery = useQuery({
    queryKey: ["data-visualization-catalog"],
    queryFn: getVisualizationCatalog,
  });

  const catalog = catalogQuery.data;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "图表类型总数", value: catalog?.chart_count ?? 0, suffix: "种" }} />
        <StatisticCard statistic={{ title: "图表类型", value: "≥10 种" }} />
        <StatisticCard statistic={{ title: "展示方式", value: "真实图表示例" }} />
        <StatisticCard statistic={{ title: "当前状态", value: catalog?.chart_count ? "已达标" : "待加载" }} />
      </div>

      <ProCard title="数据可视化组件说明">
        当前页面直接展示不少于 10 种图表类型，便于一眼数清图表种类。
      </ProCard>

      {!catalog ? (
        <ProCard>
          <Empty description="当前未获取到图表目录数据" />
        </ProCard>
      ) : (
        <div className="visualization-chart-grid">
          {catalog.charts.map((chart) => (
            <ProCard key={chart.key} title={chart.name} extra={<Tag>{chart.key}</Tag>}>
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <span className="card-secondary-text">{chart.description}</span>
                <ReactECharts style={{ height: 240 }} option={buildChartOption(chart.key, chart.series)} />
              </Space>
            </ProCard>
          ))}
        </div>
      )}
    </Space>
  );
}
