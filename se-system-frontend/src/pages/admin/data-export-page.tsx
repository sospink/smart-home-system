import {
  DownloadOutlined,
} from "@ant-design/icons";
import {
  ProFormDateTimeRangePicker,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Space, Tag } from "antd";
import { useMemo, useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { getRequestErrorDescription } from "../../lib/request";
import { exportData, queryData } from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { useAuthStore } from "../../stores/auth-store";
import type { DataQueryItem, DataQueryParams } from "../../types/api";

interface ExportFilters extends DataQueryParams {
  format: "csv" | "xlsx" | "json";
}

const initialFilters: ExportFilters = {
  keyword: "",
  sourceType: "",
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

// 合同第52条：数据导出页需支持 CSV、Excel、JSON 三种导出格式。
export function DataExportPage() {
  const { message } = App.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [filters, setFilters] = useState<ExportFilters>(initialFilters);

  const devicesQuery = useQuery({
    queryKey: ["data-export-device-options"],
    queryFn: () => listDevices({ page: 1, pageSize: 100 }),
  });

  const previewQuery = useQuery({
    queryKey: ["data-export-preview", filters],
    queryFn: () =>
      queryData({
        page: 1,
        pageSize: 10,
        deviceId: filters.deviceId,
        sourceType: filters.sourceType,
        metricType: filters.metricType,
        keyword: filters.keyword,
        startAt: filters.startAt,
        endAt: filters.endAt,
      }),
  });

  const exportMutation = useMutation({
    mutationFn: (format: "csv" | "xlsx" | "json") =>
      exportData({
        deviceId: filters.deviceId,
        sourceType: filters.sourceType,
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

  const previewItems = useMemo(() => previewQuery.data?.items ?? [], [previewQuery.data?.items]);
  const totalValue = useMemo(() => previewItems.reduce((sum, item) => sum + item.numeric_value, 0), [previewItems]);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "导出格式", value: "CSV / Excel / JSON" }} />
        <StatisticCard statistic={{ title: "预览数据", value: previewQuery.data?.total ?? 0, suffix: "条" }} />
        <StatisticCard statistic={{ title: "当前格式", value: filters.format.toUpperCase() }} />
        <StatisticCard statistic={{ title: "当前页数值和", value: totalValue.toFixed(2) }} />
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

      {previewQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="导出预览加载失败"
          description={getRequestErrorDescription(previewQuery.error, "当前无法获取导出预览数据，请稍后刷新重试。")}
        />
      ) : null}

      <QueryFilter
        defaultCollapsed={false}
        submitter={{ searchConfig: { submitText: "刷新预览", resetText: "重置条件" } }}
        onReset={async () => {
          setFilters(initialFilters);
          return true;
        }}
        onFinish={async (values) => {
          const rangeValue = values.time_range as { toDate: () => Date }[] | undefined;
          setFilters({
            keyword: values.keyword ?? "",
            deviceId: values.device_id,
            sourceType: values.source_type ?? "",
            metricType: values.metric_type ?? "",
            format: values.format ?? "xlsx",
            startAt: rangeValue?.[0]?.toDate().toISOString(),
            endAt: rangeValue?.[1]?.toDate().toISOString(),
          });
          return true;
        }}
      >
        <ProFormText name="keyword" label="关键字" placeholder="设备名称 / ProductKey / 载荷内容" />
        <ProFormSelect
          name="device_id"
          label="设备"
          fieldProps={{ allowClear: true }}
          options={(devicesQuery.data?.items ?? []).map((item) => ({
            label: item.name,
            value: item.id,
          }))}
        />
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
      </QueryFilter>

      <ProTable<DataQueryItem>
        rowKey="id"
        search={false}
        options={false}
        loading={previewQuery.isLoading}
        dataSource={previewItems}
        locale={{
          emptyText: previewQuery.isLoading ? "导出预览加载中" : <Empty description="当前筛选条件下暂无可导出数据" />,
        }}
        headerTitle="导出预览"
        toolBarRender={() => [
          <Button
            key="excel"
            type="primary"
            icon={<DownloadOutlined />}
            disabled={previewItems.length === 0 || exportMutation.isPending}
            onClick={() => exportMutation.mutate("xlsx")}
          >
            导出 Excel
          </Button>,
          <Button key="csv" disabled={previewItems.length === 0 || exportMutation.isPending} onClick={() => exportMutation.mutate("csv")}>
            导出 CSV
          </Button>,
          <Button key="json" disabled={previewItems.length === 0 || exportMutation.isPending} onClick={() => exportMutation.mutate("json")}>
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
            title: "来源",
            dataIndex: "source_type",
            width: 120,
            render: (_, record) => <Tag>{record.source_type}</Tag>,
          },
          {
            title: "指标类型",
            dataIndex: "metric_type",
            width: 140,
            render: (_, record) => <Tag color="blue">{record.metric_type}</Tag>,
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
