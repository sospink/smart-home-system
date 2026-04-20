import {
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Empty, Space, Tag, Typography } from "antd";
import { useMemo, useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  mergeDevicesWithRealtime,
  useDeviceStatusChannel,
} from "../../features/devices/realtime";
import { getRequestErrorDescription } from "../../lib/request";
import { listDevices } from "../../services/devices";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceItem } from "../../types/api";

interface MonitorFilters {
  keyword: string;
  category: string;
  status: string;
}

const categoryOptions = [
  { label: "智能照明", value: "light" },
  { label: "环境调节", value: "air_conditioner" },
  { label: "门禁控制", value: "access_control" },
  { label: "安防监控", value: "security" },
];

const categoryLabelMap = Object.fromEntries(
  categoryOptions.map((item) => [item.value, item.label]),
) as Record<string, string>;

const statusColorMap: Record<DeviceItem["status"], string> = {
  online: "success",
  offline: "default",
  disabled: "warning",
};

function formatDateTime(value?: string) {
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

// 合同第10条：实时监控面板需展示设备状态刷新频率与最近更新时间。
export function DeviceMonitorPage() {
  const currentUser = useAuthStore((state) => state.user);
  const accessToken = useAuthStore((state) => state.accessToken);
  const [filters, setFilters] = useState<MonitorFilters>({
    keyword: "",
    category: "",
    status: "",
  });
  const { realtimeState, channelStatus, lastSnapshotAt } = useDeviceStatusChannel(accessToken);

  const devicesQuery = useQuery({
    queryKey: ["devices", "monitor"],
    queryFn: () =>
      listDevices({
        page: 1,
        pageSize: 20,
      }),
  });

  const mergedItems = useMemo(() => {
    return mergeDevicesWithRealtime(devicesQuery.data?.items ?? [], realtimeState);
  }, [devicesQuery.data?.items, realtimeState]);

  const filteredItems = useMemo(() => {
    const keyword = filters.keyword.trim().toLowerCase();

    return mergedItems.filter((item) => {
      const matchesKeyword =
        !keyword ||
        [item.name, item.product_key, item.group_name]
          .join(" ")
          .toLowerCase()
          .includes(keyword);

      const matchesCategory =
        !filters.category || item.category === filters.category;
      const matchesStatus = !filters.status || item.status === filters.status;

      return matchesKeyword && matchesCategory && matchesStatus;
    });
  }, [filters, mergedItems]);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "监控设备数",
            value: filteredItems.length,
            suffix: "台",
          }}
        />
        <StatisticCard
          statistic={{
            title: "在线设备",
            value: filteredItems.filter((item) => item.status === "online").length,
            suffix: "台",
          }}
        />
        <StatisticCard
          statistic={{
            title: "刷新频率",
            value: "3秒",
            description: "默认通过 WebSocket 快照推送刷新",
          }}
        />
        <StatisticCard
          statistic={{
            title: "最近更新时间",
            value: lastSnapshotAt ? formatDateTime(lastSnapshotAt) : "-",
          }}
        />
      </div>

      <ProCard
        title="设备状态实时监控面板"
        extra={
          <Space size={8}>
            <Tag>{currentUser?.workspace_name ?? "未选择工作空间"}</Tag>
            <Tag color="processing">实时状态</Tag>
          </Space>
        }
      >
        <Typography.Text type="secondary">
          当前面板统一展示设备在线状态、信号强度、最近上报时间与分组信息，默认使用 WebSocket 进行 3 秒级刷新。
        </Typography.Text>
      </ProCard>

      {devicesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="实时监控数据加载失败"
          description={getRequestErrorDescription(devicesQuery.error, "当前无法获取设备监控列表，请稍后重试。")}
        />
      ) : null}

      <ProCard split="vertical">
        <ProCard colSpan="70%">
          <QueryFilter
            defaultCollapsed={false}
            submitter={{
              searchConfig: {
                submitText: "监控筛选",
                resetText: "重置条件",
              },
            }}
            onReset={async () => {
              setFilters({
                keyword: "",
                category: "",
                status: "",
              });
              return true;
            }}
            onFinish={async (values) => {
              setFilters({
                keyword: values.keyword ?? "",
                category: values.category ?? "",
                status: values.status ?? "",
              });
              return true;
            }}
          >
            <ProFormText
              name="keyword"
              label="关键字"
              placeholder="设备名称 / ProductKey / 分组"
            />
            <ProFormSelect
              name="category"
              label="设备分类"
              options={categoryOptions}
            />
            <ProFormSelect
              name="status"
              label="状态"
              options={[
                { label: "在线", value: "online" },
                { label: "离线", value: "offline" },
                { label: "停用", value: "disabled" },
              ]}
            />
          </QueryFilter>
        </ProCard>
        <ProCard title="实时状态通道" colSpan="30%">
          <Space direction="vertical" size={8}>
            <Tag
              color={
                channelStatus === "connected"
                  ? "success"
                  : channelStatus === "connecting"
                    ? "processing"
                    : "warning"
              }
            >
              {channelStatus === "connected"
                ? "推送通道已连接"
                : channelStatus === "connecting"
                  ? "推送通道连接中"
                  : "推送通道未连接"}
            </Tag>
            <Typography.Text type="secondary">
              设备状态、信号强度和最近上报时间将通过统一快照自动刷新。
            </Typography.Text>
            {channelStatus === "disconnected" ? (
              <Alert
                showIcon
                type="warning"
                message="实时推送暂时断开"
                description="当前展示最近一次快照结果，请检查网络或稍后重试。"
              />
            ) : null}
          </Space>
        </ProCard>
      </ProCard>

      <ProTable<DeviceItem & { signal_level?: number; reported_at?: string }>
        rowKey="id"
        search={false}
        options={false}
        loading={devicesQuery.isLoading}
        headerTitle="设备监控列表"
        dataSource={filteredItems}
        locale={{
          emptyText: devicesQuery.isLoading ? "实时监控加载中" : <Empty description="当前工作空间下暂无可监控设备" />,
        }}
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "设备名称",
            dataIndex: "name",
            width: 180,
            render: (_, record) => (
              <HorizontalText value={record.name} strong maxWidth={160} />
            ),
          },
          {
            title: "ProductKey",
            dataIndex: "product_key",
            width: 190,
            render: (_, record) => (
              <HorizontalText value={record.product_key} maxWidth={170} copyable />
            ),
          },
          {
            title: "设备分类",
            dataIndex: "category",
            width: 140,
            render: (_, record) => (
              <Tag>{categoryLabelMap[record.category] ?? record.category}</Tag>
            ),
          },
          {
            title: "所属分组",
            dataIndex: "group_name",
            width: 140,
            render: (_, record) => (
              <HorizontalText value={record.group_name || "-"} maxWidth={120} />
            ),
          },
          {
            title: "状态",
            dataIndex: "status",
            width: 120,
            render: (_, record) => (
              <Tag color={statusColorMap[record.status]}>
                {record.status === "online"
                  ? "在线"
                  : record.status === "offline"
                    ? "离线"
                    : "停用"}
              </Tag>
            ),
          },
          {
            title: "信号强度",
            dataIndex: "signal_level",
            width: 120,
            render: (_, record) =>
              record.signal_level ? `${record.signal_level}%` : "待上报",
          },
          {
            title: "最近上报",
            dataIndex: "reported_at",
            width: 200,
            render: (_, record) => formatDateTime(record.reported_at),
          },
          {
            title: "标签",
            dataIndex: "tags",
            width: 220,
            render: (_, record) => (
              <HorizontalText value={record.tags || "-"} maxWidth={200} />
            ),
          },
        ]}
      />
    </Space>
  );
}
