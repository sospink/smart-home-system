import {
  ProCard,
  ProFormDateTimeRangePicker,
  ProFormSelect,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Empty, Space } from "antd";
import { BarChart, LineChart, PieChart } from "echarts/charts";
import {
  GridComponent,
  LegendComponent,
  TitleComponent,
  TooltipComponent,
} from "echarts/components";
import { useState, useSyncExternalStore } from "react";

import { EChartsCore, echarts } from "../../components/common/echarts-core";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getDataAnalytics, getDataFilterOptions } from "../../services/data-services";
import { useAuthStore } from "../../stores/auth-store";

interface AnalyticsFilters {
  sourceScope: "real" | "sample" | "all";
  sourceType: string;
  metricType: string;
  startAt?: string;
  endAt?: string;
}

const initialFilters: AnalyticsFilters = {
  sourceScope: "real",
  sourceType: "",
  metricType: "",
};

echarts.use([
  BarChart,
  GridComponent,
  LegendComponent,
  LineChart,
  PieChart,
  TitleComponent,
  TooltipComponent,
]);

function buildSeriesOption(title: string, unit: string, series: { label: string; value: number }[]) {
  return {
    title: { text: title, left: "center", textStyle: { fontSize: 14 } },
    tooltip: { trigger: "axis", valueFormatter: (value: number) => `${value}${unit ? ` ${unit}` : ""}` },
    xAxis: { type: "category", data: series.map((item) => item.label) },
    yAxis: { type: "value" },
    series: [
      {
        data: series.map((item) => item.value),
        type: "line",
        smooth: true,
        areaStyle: {},
      },
    ],
  };
}

// 合同第50条：数据统计分析页需支持聚合、求和、均值和最值分析。
export function DataAnalyticsPage() {
  const currentUser = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState(initialFilters);
  const [optionsScope, setOptionsScope] = useState<AnalyticsFilters["sourceScope"]>("real");

  const filterOptionsQuery = useQuery({
    queryKey: ["data-filter-options", optionsScope],
    queryFn: () => getDataFilterOptions(optionsScope),
    enabled: platformReachable,
  });

  const analyticsQuery = useQuery({
    queryKey: ["data-analytics", filters],
    queryFn: () => getDataAnalytics(filters),
    enabled: Boolean(filters.metricType) && platformReachable,
  });

  const analyticsUnavailable = !platformReachable || analyticsQuery.isError;
  const analytics = analyticsUnavailable ? undefined : analyticsQuery.data;
  const filterOptions = platformReachable && !filterOptionsQuery.isError
    ? filterOptionsQuery.data
    : undefined;
  const unit = analytics?.unit ?? "";
  const valueSuffix = unit ? ` ${unit}` : "";

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "数据总量", value: analytics?.summary.count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "求和结果", value: analytics?.summary.sum ?? "-", suffix: valueSuffix }} />
        <StatisticCard statistic={{ title: "均值结果", value: analytics?.summary.average ?? "-", suffix: valueSuffix }} />
        <StatisticCard statistic={{ title: "最值范围", value: analytics ? `${analytics.summary.minimum} ~ ${analytics.summary.maximum}${valueSuffix}` : "-" }} />
      </div>

      <ProCard title="统计分析说明">
        选择单一指标后展示求和、均值、最小值、最大值、趋势均值、采样来源和设备均值排行。
      </ProCard>

      <Alert
        showIcon
        type="info"
        message="当前工作空间"
        description={`当前统计分析默认使用工作空间「${currentUser?.workspace_name ?? "未选择工作空间"}」的数据范围。`}
      />

      {analyticsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="统计分析加载失败"
          description={getRequestErrorDescription(analyticsQuery.error, "当前无法获取统计分析结果，请稍后重试。")}
        />
      ) : null}

      {filterOptionsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="数据筛选项加载失败"
          description={getRequestErrorDescription(filterOptionsQuery.error, "当前无法获取可分析指标，请稍后重试。")}
        />
      ) : null}

      <StandardFilterCard
        title="分析筛选"
        onReset={async () => {
          setFilters(initialFilters);
          setOptionsScope("real");
          return true;
        }}
        onFinish={async (values) => {
          const rangeValue = values.time_range as { toDate: () => Date }[] | undefined;
          setFilters({
            sourceScope: values.source_scope ?? "real",
            sourceType: values.source_type ?? "",
            metricType: values.metric_type ?? "",
            startAt: rangeValue?.[0]?.toDate().toISOString(),
            endAt: rangeValue?.[1]?.toDate().toISOString(),
          });
          return true;
        }}
      >
        <ProFormSelect
          name="source_scope"
          label="数据范围"
          initialValue="real"
          fieldProps={{
            allowClear: false,
            onChange: (value) => setOptionsScope(value as AnalyticsFilters["sourceScope"]),
          }}
          options={[
            { label: "真实数据", value: "real" },
            { label: "平台样例", value: "sample" },
            { label: "全部数据", value: "all" },
          ]}
        />
        <ProFormSelect
          name="source_type"
          label="数据来源"
          fieldProps={{ allowClear: true }}
          options={(filterOptions?.source_types ?? []).map((item) => ({
            label: `${item.label}（${item.count}）`,
            value: item.value,
          }))}
        />
        <ProFormSelect
          name="metric_type"
          label="指标类型"
          rules={[{ required: true, message: "请选择一个可比较指标" }]}
          fieldProps={{ allowClear: true, placeholder: "请选择单一指标" }}
          options={(filterOptions?.metric_types ?? []).map((item) => ({
            label: `${item.label}${item.unit ? `（${item.unit}）` : ""} · ${item.count} 条`,
            value: item.value,
          }))}
        />
        <ProFormDateTimeRangePicker name="time_range" label="时间范围" />
      </StandardFilterCard>

      {analyticsUnavailable ? (
        <ProCard>
          <Empty description="平台服务暂不可达，正在等待自动恢复" />
        </ProCard>
      ) : !filters.metricType ? (
        <ProCard>
          <Empty description="请选择一个指标后查看统计结果" />
        </ProCard>
      ) : !analytics || analytics.summary.count === 0 ? (
        <ProCard>
          <Empty description={analyticsQuery.isError ? "统计分析暂不可用" : "当前筛选条件下暂无可分析数据"} />
        </ProCard>
      ) : (
        <div className="analytics-chart-grid">
          <ProCard title="趋势分析">
            <EChartsCore style={{ height: 320 }} option={buildSeriesOption("指标趋势均值", unit, analytics.trend_series)} />
          </ProCard>
          <ProCard title="采样来源">
            <EChartsCore
              style={{ height: 320 }}
              option={{
                tooltip: { trigger: "item" },
                legend: { bottom: 0 },
                series: [
                  {
                    type: "pie",
                    radius: ["45%", "70%"],
                    data: analytics.source_breakdown.map((item) => ({
                      name: item.label,
                      value: item.value,
                    })),
                  },
                ],
              }}
            />
          </ProCard>
          <ProCard title="设备均值排行">
            <EChartsCore
              style={{ height: 320 }}
              option={{
                tooltip: { trigger: "axis" },
                xAxis: { type: "value" },
                yAxis: {
                  type: "category",
                  data: analytics.device_ranking.map((item) => item.label),
                },
                series: [
                  {
                    type: "bar",
                    data: analytics.device_ranking.map((item) => item.value),
                    label: {
                      show: true,
                      position: "right",
                      formatter: ({ value }: { value: number }) => `${value}${valueSuffix}`,
                    },
                  },
                ],
              }}
            />
          </ProCard>
        </div>
      )}
    </Space>
  );
}
