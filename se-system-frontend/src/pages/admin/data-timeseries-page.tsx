import {
  ProCard,
  ProDescriptions,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Space, Tag, Typography } from "antd";

import { HorizontalText } from "../../components/common/horizontal-text";
import { getDataTimeseriesOverview, queryData } from "../../services/data-services";
import type { DataQueryItem } from "../../types/api";

function formatDateTime(value?: string | null) {
  if (!value) {
    return "-";
  }

  return new Intl.DateTimeFormat("zh-CN", {
    hour12: false,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

// 合同第48条：时序数据库页需体现保留期、查询能力与海量存储口径。
export function DataTimeseriesPage() {
  const overviewQuery = useQuery({
    queryKey: ["data-timeseries-overview"],
    queryFn: getDataTimeseriesOverview,
  });

  const latestQuery = useQuery({
    queryKey: ["data-timeseries-latest-points"],
    queryFn: () => queryData({ page: 1, pageSize: 8 }),
  });

  const overview = overviewQuery.data;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "时序数据点", value: overview?.point_count ?? 0, suffix: "条" }} />
        <StatisticCard statistic={{ title: "设备数量", value: overview?.device_count ?? 0, suffix: "台" }} />
        <StatisticCard statistic={{ title: "指标类型", value: overview?.metric_type_count ?? 0, suffix: "类" }} />
        <StatisticCard statistic={{ title: "保留期限", value: `${overview?.retention_days ?? 180} 天` }} />
      </div>

      <ProCard title="时序数据库说明">
        <Typography.Text type="secondary">
          当前演示环境使用 MySQL 兼容时序存储，统一提供过去 180 天数据保留口径、组合查询和聚合分析能力。
        </Typography.Text>
      </ProCard>

      <ProDescriptions
        column={2}
        dataSource={overview}
        columns={[
          { title: "当前存储模式", dataIndex: "storage_mode" },
          { title: "保留期限", dataIndex: "retention_days", render: (_, record) => `${record.retention_days} 天` },
          { title: "最新上报时间", dataIndex: "latest_reported_at", render: (_, record) => formatDateTime(record.latest_reported_at) },
          { title: "演示环境说明", dataIndex: "current_environment", span: 2, render: (_, record) => <HorizontalText value={record.current_environment} maxWidth={860} /> },
          {
            title: "支持来源",
            dataIndex: "source_types",
            span: 2,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                {record.source_types.map((item) => (
                  <Tag key={item}>{item}</Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "查询能力",
            dataIndex: "query_capabilities",
            span: 2,
            render: (_, record) => (
              <Space direction="vertical" size={8}>
                {record.query_capabilities.map((item) => (
                  <Typography.Text key={item}>{item}</Typography.Text>
                ))}
              </Space>
            ),
          },
        ]}
      />

      <ProTable<DataQueryItem>
        rowKey="id"
        search={false}
        options={false}
        loading={latestQuery.isLoading}
        dataSource={latestQuery.data?.items ?? []}
        headerTitle="最新时序数据样本"
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "设备名称",
            dataIndex: "device_name",
            width: 160,
            render: (_, record) => <HorizontalText value={record.device_name} strong maxWidth={140} />,
          },
          {
            title: "指标类型",
            dataIndex: "metric_type",
            width: 140,
            render: (_, record) => <Tag>{record.metric_type}</Tag>,
          },
          {
            title: "数据来源",
            dataIndex: "source_type",
            width: 120,
          },
          {
            title: "数值",
            dataIndex: "numeric_value",
            width: 120,
            render: (_, record) => `${record.numeric_value}${record.unit ? ` ${record.unit}` : ""}`,
          },
          {
            title: "上报时间",
            dataIndex: "reported_at",
            width: 180,
            render: (_, record) => formatDateTime(record.reported_at),
          },
          {
            title: "载荷摘要",
            dataIndex: "payload_json",
            width: 300,
            render: (_, record) => <HorizontalText value={record.payload_json} maxWidth={260} />,
          },
        ]}
      />
    </Space>
  );
}
