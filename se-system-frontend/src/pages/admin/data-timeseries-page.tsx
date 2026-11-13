import {
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Descriptions, Empty, Segmented, Space, Tag, Typography } from "antd";
import { useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getDataTimeseriesOverview, queryData } from "../../services/data-services";
import { useAuthStore } from "../../stores/auth-store";
import type { DataQueryItem, DataTimeseriesOverview } from "../../types/api";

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
  const currentUser = useAuthStore((state) => state.user);
  const currentWorkspaceCode = currentUser?.tenant_code ?? "";
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const queryEnabled = Boolean(currentWorkspaceCode) && platformReachable;
  const [sourceScope, setSourceScope] = useState<"real" | "sample" | "all">("real");

  const overviewQuery = useQuery({
    queryKey: ["data-timeseries-overview", currentWorkspaceCode, sourceScope],
    queryFn: () => getDataTimeseriesOverview(sourceScope),
    enabled: queryEnabled,
    refetchOnMount: "always",
    refetchOnReconnect: true,
  });

  const latestQuery = useQuery({
    queryKey: ["data-timeseries-latest-points", currentWorkspaceCode, sourceScope],
    queryFn: () => queryData({ page: 1, pageSize: 8, sourceScope }),
    enabled: queryEnabled,
    refetchOnMount: "always",
    refetchOnReconnect: true,
  });

  const overviewUnavailable = !platformReachable || overviewQuery.isError;
  const latestUnavailable = !platformReachable || latestQuery.isError;
  const overview: DataTimeseriesOverview | undefined = overviewUnavailable ? undefined : overviewQuery.data;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "时序数据点", value: overview?.point_count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "设备数量", value: overview?.device_count ?? "-", suffix: "台" }} />
        <StatisticCard statistic={{ title: "指标类型", value: overview?.metric_type_count ?? "-", suffix: "类" }} />
        <StatisticCard statistic={{ title: "保留期限", value: overview ? `${overview.retention_days} 天` : "-" }} />
      </div>

      <Segmented
        block
        value={sourceScope}
        options={[
          { label: "真实数据", value: "real" },
          { label: "平台样例", value: "sample" },
          { label: "全部数据", value: "all" },
        ]}
        onChange={(value) => setSourceScope(value as "real" | "sample" | "all")}
      />

      <Alert
        showIcon
        type={overview?.storage_available ? "success" : "warning"}
        message={overviewUnavailable ? "InfluxDB 时序归档状态未知" : overview?.storage_available ? "InfluxDB 时序归档正常" : "InfluxDB 时序归档不可用"}
        description={overview?.storage_status ?? "平台服务恢复后自动重新确认时序归档状态。"}
      />

      <Alert
        showIcon
        type="info"
        message={`数据范围：${currentUser?.workspace_name ?? "未选择工作空间"}`}
      />

      {!currentWorkspaceCode ? (
        <Alert
          showIcon
          type="warning"
          message="等待登录态恢复"
          description="当前尚未取得工作空间信息，时序数据库请求会在登录态恢复后自动发起。"
        />
      ) : null}

      {overviewQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="时序数据库总览加载失败"
          description={getRequestErrorDescription(overviewQuery.error, "当前无法获取时序数据库总览，请稍后重试。")}
          action={
            <Button size="small" onClick={() => void overviewQuery.refetch()}>
              重试总览
            </Button>
          }
        />
      ) : null}

      {latestQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="最新时序数据样本加载失败"
          description={getRequestErrorDescription(latestQuery.error, "当前无法获取最新时序数据样本，请稍后重试。")}
          action={
            <Button size="small" onClick={() => void latestQuery.refetch()}>
              重试样本
            </Button>
          }
        />
      ) : null}

      <Descriptions
        bordered
        size="small"
        column={2}
        items={[
          { key: "storage-mode", label: "当前存储模式", children: overview?.storage_mode ?? "-" },
          { key: "retention-days", label: "保留期限", children: overview ? `${overview.retention_days} 天` : "-" },
          { key: "influx-org", label: "InfluxDB组织", children: overview ? overview.influx_org || "未配置" : "-" },
          { key: "influx-bucket", label: "InfluxDB Bucket", children: overview ? overview.influx_bucket || "未配置" : "-" },
          { key: "index-count", label: "MySQL查询索引", children: overview ? `${overview.point_count} 条` : "-" },
          { key: "archive-count", label: "InfluxDB归档点", children: overview ? `${overview.archived_point_count} 条` : "-" },
          { key: "latest-reported-at", label: "最新上报时间", span: 2, children: formatDateTime(overview?.latest_reported_at) },
          {
            key: "source-types",
            label: "支持来源",
            span: 2,
            children: (
              <Space size={[6, 6]} wrap>
                {(overview?.source_types ?? []).map((item) => (
                  <Tag key={item}>{item}</Tag>
                ))}
              </Space>
            ),
          },
          {
            key: "query-capabilities",
            label: "查询能力",
            span: 2,
            children: (
              <Space direction="vertical" size={8}>
                {(overview?.query_capabilities ?? []).map((item) => (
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
        loading={latestQuery.isLoading && !latestUnavailable}
        dataSource={latestUnavailable ? [] : latestQuery.data?.items ?? []}
        headerTitle="最新时序数据样本"
        locale={{
          emptyText: latestUnavailable
            ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
            : latestQuery.isLoading
              ? "时序数据样本加载中"
              : <Empty description="当前数据范围暂无时序样本" />,
        }}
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
            render: (_, record) => <Tag>{record.metric_label || record.metric_type}</Tag>,
          },
          {
            title: "数据来源",
            dataIndex: "source_label",
            width: 120,
          },
          {
            title: "数值",
            dataIndex: "numeric_value",
            width: 120,
            render: (_, record) => {
              if (record.metric_type === "online") {
                return record.numeric_value >= 0.5 ? "在线" : "离线";
              }
              if (record.metric_type === "switch_state") {
                return record.numeric_value >= 0.5 ? "开启" : "关闭";
              }
              return `${record.numeric_value}${record.unit ? ` ${record.unit}` : ""}`;
            },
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
