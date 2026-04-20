import {
  ProCard,
  ProFormDateTimeRangePicker,
  ProFormSelect,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Empty, Space } from "antd";
import ReactECharts from "echarts-for-react";
import { useState } from "react";

import { getRequestErrorDescription } from "../../lib/request";
import { getDataAnalytics } from "../../services/data-services";
import { useAuthStore } from "../../stores/auth-store";

interface AnalyticsFilters {
  sourceType: string;
  metricType: string;
  startAt?: string;
  endAt?: string;
}

const initialFilters: AnalyticsFilters = {
  sourceType: "",
  metricType: "",
};

function buildSeriesOption(title: string, series: { label: string; value: number }[]) {
  return {
    title: { text: title, left: "center", textStyle: { fontSize: 14 } },
    tooltip: { trigger: "axis" },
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
  const [filters, setFilters] = useState(initialFilters);

  const analyticsQuery = useQuery({
    queryKey: ["data-analytics", filters],
    queryFn: () => getDataAnalytics(filters),
  });

  const analytics = analyticsQuery.data;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "数据总量", value: analytics?.summary.count ?? 0, suffix: "条" }} />
        <StatisticCard statistic={{ title: "求和结果", value: analytics?.summary.sum ?? 0 }} />
        <StatisticCard statistic={{ title: "均值结果", value: analytics?.summary.average ?? 0 }} />
        <StatisticCard statistic={{ title: "最值范围", value: `${analytics?.summary.minimum ?? 0} ~ ${analytics?.summary.maximum ?? 0}` }} />
      </div>

      <ProCard title="统计分析说明">
        当前页面统一展示求和、均值、最小值、最大值以及趋势与设备排行，便于快速完成聚合分析演示。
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

      <QueryFilter
        defaultCollapsed={false}
        submitter={{ searchConfig: { submitText: "分析筛选", resetText: "重置条件" } }}
        onReset={async () => {
          setFilters(initialFilters);
          return true;
        }}
        onFinish={async (values) => {
          const rangeValue = values.time_range as { toDate: () => Date }[] | undefined;
          setFilters({
            sourceType: values.source_type ?? "",
            metricType: values.metric_type ?? "",
            startAt: rangeValue?.[0]?.toDate().toISOString(),
            endAt: rangeValue?.[1]?.toDate().toISOString(),
          });
          return true;
        }}
      >
        <ProFormSelect
          name="source_type"
          label="数据来源"
          fieldProps={{ allowClear: true }}
          options={[
            { label: "状态数据", value: "status" },
            { label: "传感器数据", value: "sensor" },
            { label: "操作日志", value: "operation" },
          ]}
        />
        <ProFormSelect
          name="metric_type"
          label="指标类型"
          fieldProps={{ allowClear: true }}
          options={[
            "online_rate",
            "response_time",
            "temperature",
            "humidity",
            "pm25",
            "command_count",
            "success_rate",
            "energy_kwh",
          ].map((item) => ({ label: item, value: item }))}
        />
        <ProFormDateTimeRangePicker name="time_range" label="时间范围" />
      </QueryFilter>

      {!analytics || analytics.summary.count === 0 ? (
        <ProCard>
          <Empty description={analyticsQuery.isError ? "统计分析暂不可用" : "当前筛选条件下暂无可分析数据"} />
        </ProCard>
      ) : (
        <div className="analytics-chart-grid">
          <ProCard title="趋势分析">
            <ReactECharts style={{ height: 320 }} option={buildSeriesOption("趋势曲线", analytics.trend_series)} />
          </ProCard>
          <ProCard title="来源占比">
            <ReactECharts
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
          <ProCard title="设备排行">
            <ReactECharts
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
