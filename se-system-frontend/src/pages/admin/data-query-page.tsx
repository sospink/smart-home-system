import {
  ProFormDateTimeRangePicker,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Empty, Space, Tag } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getDataFilterOptions, queryData } from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { useAuthStore } from "../../stores/auth-store";
import type { DataQueryItem } from "../../types/api";

interface QueryFilters {
  keyword: string;
  deviceId?: number;
  sourceType: string;
  sourceScope: "real" | "sample" | "all";
  metricType: string;
  startAt?: string;
  endAt?: string;
}

interface PaginationState {
  current: number;
  pageSize: number;
}

const initialFilters: QueryFilters = {
  keyword: "",
  sourceType: "",
  sourceScope: "real",
  metricType: "",
};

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
    second: "2-digit",
  }).format(new Date(value));
}

function formatDataValue(record: DataQueryItem) {
  if (record.metric_type === "switch_state") {
    return record.string_value === "on" ? "开启" : "关闭";
  }
  if (record.metric_type === "online") {
    return record.string_value === "online" || record.numeric_value >= 0.5 ? "在线" : "离线";
  }
  return `${record.numeric_value}${record.unit ? ` ${record.unit}` : ""}`;
}

// 合同第49条：数据查询页需支持时间、设备和数据类型组合查询。
export function DataQueryPage() {
  const currentUser = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState<QueryFilters>(initialFilters);
  const [optionsScope, setOptionsScope] = useState<QueryFilters["sourceScope"]>("real");
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 10 });

  const devicesQuery = useQuery({
    queryKey: ["data-query-device-options", optionsScope],
    queryFn: () => listDevices({ page: 1, pageSize: 100, sourceScope: optionsScope }),
    enabled: platformReachable,
  });

  const filterOptionsQuery = useQuery({
    queryKey: ["data-filter-options", optionsScope],
    queryFn: () => getDataFilterOptions(optionsScope),
    enabled: platformReachable,
  });

  const queryResult = useQuery({
    queryKey: ["data-query", filters, pagination],
    queryFn: () =>
      queryData({
        page: pagination.current,
        pageSize: pagination.pageSize,
        deviceId: filters.deviceId,
        sourceType: filters.sourceType,
        sourceScope: filters.sourceScope,
        metricType: filters.metricType,
        keyword: filters.keyword,
        startAt: filters.startAt,
        endAt: filters.endAt,
      }),
    enabled: platformReachable,
  });

  const queryUnavailable = !platformReachable || queryResult.isError;
  const queryDataReady = !queryUnavailable && Boolean(queryResult.data);
  const deviceOptions = platformReachable && !devicesQuery.isError
    ? devicesQuery.data?.items ?? []
    : [];
  const filterOptions = platformReachable && !filterOptionsQuery.isError
    ? filterOptionsQuery.data
    : undefined;
  const items = useMemo(
    () => (queryUnavailable ? [] : queryResult.data?.items ?? []),
    [queryResult.data?.items, queryUnavailable],
  );
  const metricCount = useMemo(() => new Set(items.map((item) => item.metric_type)).size, [items]);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "查询结果", value: queryDataReady ? queryResult.data?.total ?? 0 : "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "当前页", value: queryDataReady ? items.length : "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "当前页指标", value: queryDataReady ? metricCount : "-", suffix: "类" }} />
        <StatisticCard statistic={{ title: "组合查询", value: "时间 / 设备 / 类型" }} />
      </div>

      <Alert
        showIcon
        type="info"
        message="当前工作空间"
        description={`当前查询默认使用工作空间「${currentUser?.workspace_name ?? "未选择工作空间"}」的数据范围。`}
      />

      {devicesQuery.isError ? (
        <Alert
          showIcon
          type="warning"
          message="设备选项加载失败"
          description={getRequestErrorDescription(devicesQuery.error, "当前无法获取设备筛选项，请稍后重试。")}
        />
      ) : null}

      {filterOptionsQuery.isError ? (
        <Alert
          showIcon
          type="warning"
          message="数据筛选项加载失败"
          description={getRequestErrorDescription(filterOptionsQuery.error, "当前无法获取数据来源和指标选项，请稍后重试。")}
        />
      ) : null}

      {queryResult.isError ? (
        <Alert
          showIcon
          type="error"
          message="数据查询失败"
          description={getRequestErrorDescription(queryResult.error, "当前无法完成数据查询，请稍后重试。")}
        />
      ) : null}

      <StandardFilterCard
        title="数据查询"
        onReset={async () => {
          setFilters(initialFilters);
          setOptionsScope("real");
          setPagination({ current: 1, pageSize: 10 });
          return true;
        }}
        onFinish={async (values) => {
          const rangeValue = values.time_range as { toDate: () => Date }[] | undefined;
          setFilters({
            keyword: values.keyword ?? "",
            deviceId: values.device_id,
            sourceType: values.source_type ?? "",
            sourceScope: values.source_scope ?? "real",
            metricType: values.metric_type ?? "",
            startAt: rangeValue?.[0]?.toDate().toISOString(),
            endAt: rangeValue?.[1]?.toDate().toISOString(),
          });
          setPagination((current) => ({ ...current, current: 1 }));
          return true;
        }}
      >
        <ProFormSelect
          name="source_scope"
          label="数据范围"
          initialValue="real"
          fieldProps={{
            allowClear: false,
            onChange: (value) => setOptionsScope(value as QueryFilters["sourceScope"]),
          }}
          options={[
            { label: "真实数据", value: "real" },
            { label: "平台样例", value: "sample" },
            { label: "全部数据", value: "all" },
          ]}
        />
        <ProFormText name="keyword" label="关键字" placeholder="设备名称 / ProductKey / 载荷内容" />
        <ProFormSelect
          name="device_id"
          label="设备"
          fieldProps={{ allowClear: true }}
          options={deviceOptions.map((item) => ({
            label: item.name,
            value: item.id,
          }))}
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
          fieldProps={{ allowClear: true }}
          options={(filterOptions?.metric_types ?? []).map((item) => ({
            label: `${item.label}${item.unit ? `（${item.unit}）` : ""} · ${item.count} 条`,
            value: item.value,
          }))}
        />
        <ProFormDateTimeRangePicker name="time_range" label="时间范围" />
      </StandardFilterCard>

      <ProTable<DataQueryItem>
        rowKey="id"
        search={false}
        options={false}
        loading={queryResult.isLoading && !queryUnavailable}
        dataSource={items}
        locale={{
          emptyText: queryUnavailable
            ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
            : queryResult.isLoading
              ? "数据查询中"
              : <Empty description="当前筛选条件下暂无查询结果" />,
        }}
        headerTitle="数据查询结果"
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: queryUnavailable ? 0 : queryResult.data?.total ?? 0,
          position: ["bottomRight"],
          onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
        }}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "设备名称",
            dataIndex: "device_name",
            width: 160,
            render: (_, record) => <HorizontalText value={record.device_name} strong maxWidth={140} />,
          },
          {
            title: "ProductKey",
            dataIndex: "product_key",
            width: 160,
            render: (_, record) => <HorizontalText value={record.product_key} copyable maxWidth={140} />,
          },
          {
            title: "数据性质",
            dataIndex: "is_sample",
            width: 110,
            render: (_, record) => record.is_sample ? <Tag>平台样例</Tag> : <Tag color="success">真实数据</Tag>,
          },
          {
            title: "数据来源",
            dataIndex: "source_type",
            width: 120,
            render: (_, record) => <Tag>{record.source_label || record.source_type}</Tag>,
          },
          {
            title: "指标类型",
            dataIndex: "metric_type",
            width: 140,
            render: (_, record) => <Tag color="blue">{record.metric_label || record.metric_type}</Tag>,
          },
          {
            title: "数值",
            dataIndex: "numeric_value",
            width: 120,
            render: (_, record) => formatDataValue(record),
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
            width: 280,
            render: (_, record) => <HorizontalText value={record.payload_json} maxWidth={240} />,
          },
        ]}
      />
    </Space>
  );
}
