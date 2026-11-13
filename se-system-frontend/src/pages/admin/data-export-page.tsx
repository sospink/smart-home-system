import {
  DownloadOutlined,
} from "@ant-design/icons";
import {
  ProFormDateTimeRangePicker,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Space, Tag } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { exportData, getDataFilterOptions, queryData } from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { useAuthStore } from "../../stores/auth-store";
import type { DataQueryItem, DataQueryParams } from "../../types/api";

interface ExportFilters extends DataQueryParams {
  format: "csv" | "xlsx" | "json";
}

const initialFilters: ExportFilters = {
  keyword: "",
  sourceType: "",
  sourceScope: "real",
  metricType: "",
  format: "xlsx",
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

// 合同第52条：数据导出页需支持 CSV、Excel、JSON 三种导出格式。
export function DataExportPage() {
  const { message } = App.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState<ExportFilters>(initialFilters);
  const [optionsScope, setOptionsScope] = useState<NonNullable<DataQueryParams["sourceScope"]>>("real");

  const devicesQuery = useQuery({
    queryKey: ["data-export-device-options", optionsScope],
    queryFn: () => listDevices({ page: 1, pageSize: 100, sourceScope: optionsScope }),
    enabled: platformReachable,
  });

  const filterOptionsQuery = useQuery({
    queryKey: ["data-filter-options", optionsScope],
    queryFn: () => getDataFilterOptions(optionsScope),
    enabled: platformReachable,
  });

  const previewQuery = useQuery({
    queryKey: ["data-export-preview", filters],
    queryFn: () =>
      queryData({
        page: 1,
        pageSize: 10,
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

  const exportMutation = useMutation({
    mutationFn: (format: "csv" | "xlsx" | "json") =>
      exportData({
        deviceId: filters.deviceId,
        sourceType: filters.sourceType,
        sourceScope: filters.sourceScope,
        metricType: filters.metricType,
        keyword: filters.keyword,
        startAt: filters.startAt,
        endAt: filters.endAt,
        format,
      }),
    onSuccess: (response, format) => {
      const contentDisposition = response.headers["content-disposition"] as string | undefined;
      const matchedFileName = contentDisposition?.match(/filename="(.+)"/)?.[1];
      const fileName = matchedFileName || `smart-home-export.${format}`;
      const blobUrl = window.URL.createObjectURL(response.data);
      const link = document.createElement("a");
      link.href = blobUrl;
      link.download = fileName;
      link.click();
      window.URL.revokeObjectURL(blobUrl);
      message.success("导出数据成功");
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "导出数据失败")),
  });

  const previewUnavailable = !platformReachable || previewQuery.isError;
  const devicesUnavailable = !platformReachable || devicesQuery.isError;
  const filterOptionsUnavailable = !platformReachable || filterOptionsQuery.isError;
  const previewDataReady = !previewUnavailable && Boolean(previewQuery.data);
  const exportUnavailable =
    previewUnavailable ||
    devicesUnavailable ||
    filterOptionsUnavailable ||
    previewQuery.isFetching ||
    devicesQuery.isFetching ||
    filterOptionsQuery.isFetching ||
    !previewQuery.data ||
    !devicesQuery.data ||
    !filterOptionsQuery.data;
  const deviceOptions = devicesUnavailable ? [] : devicesQuery.data?.items ?? [];
  const filterOptions = filterOptionsUnavailable ? undefined : filterOptionsQuery.data;
  const previewItems = useMemo(
    () => (previewUnavailable ? [] : previewQuery.data?.items ?? []),
    [previewQuery.data?.items, previewUnavailable],
  );
  const metricCount = useMemo(() => new Set(previewItems.map((item) => item.metric_type)).size, [previewItems]);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "导出格式", value: "CSV / Excel / JSON" }} />
        <StatisticCard statistic={{ title: "预览数据", value: previewDataReady ? previewQuery.data?.total ?? 0 : "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "当前格式", value: filters.format.toUpperCase() }} />
        <StatisticCard statistic={{ title: "当前页指标", value: previewDataReady ? metricCount : "-", suffix: "类" }} />
      </div>

      <Alert
        showIcon
        type="info"
        message="当前工作空间"
        description={`当前导出默认使用工作空间「${currentUser?.workspace_name ?? "未选择工作空间"}」的数据范围。`}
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

      {previewQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="导出预览加载失败"
          description={getRequestErrorDescription(previewQuery.error, "当前无法获取导出预览数据，请稍后刷新重试。")}
        />
      ) : null}

      <StandardFilterCard
        title="导出筛选"
        onReset={async () => {
          setFilters(initialFilters);
          setOptionsScope("real");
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
            format: values.format ?? "xlsx",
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
            onChange: (value) => setOptionsScope(value as NonNullable<DataQueryParams["sourceScope"]>),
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
        <ProFormSelect
          name="format"
          label="导出格式"
          initialValue="xlsx"
          fieldProps={{ allowClear: false }}
          options={[
            { label: "Excel", value: "xlsx" },
            { label: "CSV", value: "csv" },
            { label: "JSON", value: "json" },
          ]}
        />
      </StandardFilterCard>

      <ProTable<DataQueryItem>
        rowKey="id"
        search={false}
        options={false}
        loading={previewQuery.isLoading && !previewUnavailable}
        dataSource={previewItems}
        locale={{
          emptyText: previewUnavailable
            ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
            : previewQuery.isLoading
              ? "导出预览加载中"
              : <Empty description="当前筛选条件下暂无可导出数据" />,
        }}
        headerTitle="导出预览"
        toolBarRender={() => [
          <Button
            key="excel"
            type="primary"
            icon={<DownloadOutlined />}
            disabled={exportUnavailable || previewItems.length === 0 || exportMutation.isPending}
            onClick={() => exportMutation.mutate("xlsx")}
          >
            导出 Excel
          </Button>,
          <Button key="csv" disabled={exportUnavailable || previewItems.length === 0 || exportMutation.isPending} onClick={() => exportMutation.mutate("csv")}>
            导出 CSV
          </Button>,
          <Button key="json" disabled={exportUnavailable || previewItems.length === 0 || exportMutation.isPending} onClick={() => exportMutation.mutate("json")}>
            导出 JSON
          </Button>,
        ]}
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
            title: "数据性质",
            dataIndex: "is_sample",
            width: 110,
            render: (_, record) => record.is_sample ? <Tag>平台样例</Tag> : <Tag color="success">真实数据</Tag>,
          },
          {
            title: "来源",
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
            title: "载荷",
            dataIndex: "payload_json",
            width: 320,
            render: (_, record) => <HorizontalText value={record.payload_json} maxWidth={280} />,
          },
        ]}
      />
    </Space>
  );
}
