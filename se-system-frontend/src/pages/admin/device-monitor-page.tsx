import {
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Empty, Segmented, Space, Tag, Typography } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";
import { useNavigate } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  isLiveDeviceStatus,
  mergeDevicesWithRealtime,
  useDeviceStatusChannel,
} from "../../features/devices/realtime";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { listDeviceGateways } from "../../services/device-management";
import { listDevices } from "../../services/devices";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceItem } from "../../types/api";

interface MonitorFilters {
  keyword: string;
  category: string;
  status: string;
}

type DeviceSourceScope = "real" | "sample" | "all";

const categoryOptions = [
  { label: "智能照明", value: "light" },
  { label: "环境调节", value: "air_conditioner" },
  { label: "门禁控制", value: "access_control" },
  { label: "安防监控", value: "security" },
  { label: "传感诊断", value: "sensor" },
];

const categoryLabelMap = Object.fromEntries(
  categoryOptions.map((item) => [item.value, item.label]),
) as Record<string, string>;

const protocolLabelMap: Record<string, string> = {
  zigbee: "Zigbee",
  wifi: "WiFi",
  ble: "BLE蓝牙协议",
  mqtt: "MQTT",
  home_assistant: "Home Assistant",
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

function hasDeviceAlarm(alarmInfo?: string) {
  const normalized = alarmInfo?.trim();
  return Boolean(normalized && normalized !== "无告警");
}

function renderMonitorStatus(record: DeviceItem & { status_source?: string }) {
  const statusLabel = record.status === "online"
    ? "在线"
    : record.status === "offline"
      ? "离线"
      : "停用";

  if (!isLiveDeviceStatus(record.status_source)) {
    return (
      <Space size={4} wrap={false}>
        <Tag>{`历史${statusLabel}`}</Tag>
        <Tag>快照</Tag>
      </Space>
    );
  }

  return (
    <Space size={4} wrap={false}>
      <Tag color={record.status === "online" ? "success" : record.status === "offline" ? "warning" : "default"}>
        {statusLabel}
      </Tag>
      <Tag color="success">实时</Tag>
    </Space>
  );
}

function renderAlarmInfo(alarmInfo?: string) {
  const normalized = alarmInfo?.trim() || "";
  if (!normalized) {
    return <Tag>未上报</Tag>;
  }
  const hasAlarm = hasDeviceAlarm(normalized);

  return (
    <Space size={8}>
      <Tag color={hasAlarm ? "warning" : "success"}>
        {hasAlarm ? "需关注" : "正常"}
      </Tag>
      <HorizontalText value={normalized} maxWidth={190} />
    </Space>
  );
}

function renderRunningParams(
  record: DeviceItem & { signal_level?: number | null },
  gatewayLabelMap: Record<string, string>,
) {
  const signalLevel = record.signal_level === null || record.signal_level === undefined
    ? "信号未上报"
    : `信号 ${record.signal_level}%`;
  const protocolLabel =
    protocolLabelMap[record.protocol_type] ?? (record.protocol_type || "未绑定协议");
  const gatewayLabel =
    gatewayLabelMap[record.gateway_code] ?? (record.gateway_code || "未绑定网关");

  return (
    <Space direction="vertical" size={4} style={{ width: "100%" }}>
      <Space size={6} style={{ whiteSpace: "nowrap" }}>
        <Tag color={record.signal_level === null || record.signal_level === undefined ? "default" : "blue"}>
          {signalLevel}
        </Tag>
        <Tag>{protocolLabel}</Tag>
      </Space>
      <Space size={4} style={{ minWidth: 0, width: "100%" }}>
        <Typography.Text type="secondary">网关</Typography.Text>
        <HorizontalText value={gatewayLabel} maxWidth={210} />
      </Space>
    </Space>
  );
}

function formatSourceMessageForScope(
  message: string,
  sourceScope: DeviceSourceScope,
  realEntityCount: number,
) {
  if (sourceScope === "sample") {
    return "平台样例状态来自持久化记录";
  }
  if (sourceScope === "all") {
    return message;
  }

  const sourceDescription = message
    .replace(/；当前快照含 \d+ 条真实接入实体、\d+ 条平台样例记录$/, "")
    .trim();
  const scopeSummary = `当前视图含 ${realEntityCount} 条真实接入实体`;
  return sourceDescription ? `${sourceDescription}；${scopeSummary}` : scopeSummary;
}

// 合同第10条：实时监控面板需展示设备在线状态、运行参数、告警信息与刷新频率。
export function DeviceMonitorPage() {
  const navigate = useNavigate();
  const currentUser = useAuthStore((state) => state.user);
  const accessToken = useAuthStore((state) => state.accessToken);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState<MonitorFilters>({
    keyword: "",
    category: "",
    status: "",
  });
  const [sourceScope, setSourceScope] = useState<DeviceSourceScope>("real");
  const {
    realtimeState,
    channelStatus,
    sourceStatus,
    sourceMessage,
    refreshedAt,
  } = useDeviceStatusChannel(platformReachable ? accessToken : null);

  const displayedSourceStatus = sourceScope === "sample" ? "snapshot" : sourceStatus;
  const displayedSourceLabel = sourceScope === "sample"
    ? "平台记录快照"
    : displayedSourceStatus === "live"
      ? "HA 实时回读"
      : displayedSourceStatus === "partial"
        ? "部分实时"
        : "最近同步快照";
  const displayedUpdateAt = sourceScope !== "sample" && displayedSourceStatus === "live"
    ? refreshedAt
    : "";

  const devicesQuery = useQuery({
    queryKey: ["devices", "monitor", sourceScope],
    queryFn: () =>
      listDevices({
        page: 1,
        pageSize: 100,
        sourceScope,
      }),
    enabled: platformReachable,
  });

  const gatewaysQuery = useQuery({
    queryKey: ["device-gateway", "monitor-options"],
    queryFn: listDeviceGateways,
    enabled: platformReachable,
  });

  const devicesUnavailable = !platformReachable || devicesQuery.isError;
  const gatewaysUnavailable = !platformReachable || gatewaysQuery.isError;

  const gatewayLabelMap = useMemo(
    () => Object.fromEntries((gatewaysUnavailable ? [] : gatewaysQuery.data ?? []).map((item) => [item.gateway_code, item.name])),
    [gatewaysQuery.data, gatewaysUnavailable],
  );

  const visibleDevices = useMemo(
    () => devicesUnavailable ? [] : devicesQuery.data?.items ?? [],
    [devicesQuery.data?.items, devicesUnavailable],
  );
  const accessRestricted = !devicesUnavailable && (devicesQuery.data?.access_restricted ?? false);
  const hasVisibleRealDevices = visibleDevices.some(
    (item) => item.source_kind === "real",
  );
  const visibleRealDeviceCount = visibleDevices.filter(
    (item) => item.source_kind === "real",
  ).length;
  const shouldShowRestrictedSource =
    accessRestricted && sourceScope !== "sample" && !hasVisibleRealDevices;

  const effectiveSourceStatus = devicesUnavailable || shouldShowRestrictedSource ? "snapshot" : displayedSourceStatus;
  const effectiveSourceLabel = devicesUnavailable
    ? "平台状态未知"
    : shouldShowRestrictedSource
      ? "设备范围受限"
      : displayedSourceLabel;
  const effectiveSourceMessage = devicesUnavailable
    ? "平台服务暂不可达，实时数据已隐藏，恢复后将自动重新加载"
    : shouldShowRestrictedSource
      ? "当前账号设备访问范围内暂无真实接入实体"
      : formatSourceMessageForScope(sourceMessage, sourceScope, visibleRealDeviceCount);

  const mergedItems = useMemo(() => {
    return mergeDevicesWithRealtime(visibleDevices, devicesUnavailable ? {} : realtimeState);
  }, [devicesUnavailable, realtimeState, visibleDevices]);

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
  const currentOnlineCount = filteredItems.filter(
    (item) => isLiveDeviceStatus(item.status_source) && item.status === "online",
  ).length;
  const alarmRecordCount = filteredItems.filter((item) =>
    hasDeviceAlarm(item.alarm_info),
  ).length;
  const latestRecordAt = filteredItems.reduce<string>((latest, item) => {
    const current = item.reported_at || item.last_sync_at || "";
    return current && (!latest || new Date(current).getTime() > new Date(latest).getTime()) ? current : latest;
  }, "");

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div
        className="table-summary"
        style={{ gridTemplateColumns: "repeat(5, minmax(0, 1fr))" }}
      >
        <StatisticCard
          statistic={{
            title: "监控实体数",
            value: devicesUnavailable || !devicesQuery.data ? "-" : filteredItems.length,
            suffix: "条",
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前在线实体",
            value: devicesUnavailable || !devicesQuery.data ? "-" : currentOnlineCount,
            suffix: "条",
            description: effectiveSourceStatus === "snapshot" ? "当前状态未知" : "来自本轮实时回读",
          }}
        />
        <StatisticCard
          statistic={{
            title: "告警记录",
            value: devicesUnavailable || !devicesQuery.data ? "-" : alarmRecordCount,
            suffix: "条",
            description: "来自最近状态记录",
          }}
        />
        <StatisticCard
          statistic={{
            title: "刷新频率",
            value: devicesUnavailable ? "-" : "3秒",
            description: devicesUnavailable
              ? "平台状态未知"
              : effectiveSourceStatus === "live"
                ? "HA 状态只读回读"
                : "状态快照推送",
          }}
        />
        <StatisticCard
          statistic={{
            title: displayedUpdateAt ? "实时回读时间" : "最近状态记录",
            value: devicesUnavailable ? "-" : formatDateTime(displayedUpdateAt || latestRecordAt),
          }}
        />
      </div>

      <Space wrap size={12} style={{ justifyContent: "space-between", width: "100%" }}>
        <Segmented<DeviceSourceScope>
          value={sourceScope}
          onChange={(value) => {
            setSourceScope(value);
            setFilters({ keyword: "", category: "", status: "" });
          }}
          options={[
            { label: "真实接入", value: "real" },
            { label: "平台样例", value: "sample" },
            { label: "全部设备", value: "all" },
          ]}
        />
        <Space wrap size={8}>
          <Tag>{currentUser?.workspace_name ?? "未选择工作空间"}</Tag>
          <Tag
            color={
              !platformReachable
                ? "error"
                : channelStatus === "connected"
                ? "success"
                : channelStatus === "connecting"
                  ? "processing"
                  : "warning"
            }
          >
            {!platformReachable
              ? "平台服务不可达"
              : channelStatus === "connected"
              ? "实时通道已连接"
              : channelStatus === "connecting"
                ? "实时通道连接中"
                : "实时通道未连接"}
          </Tag>
          <Tag
            color={
              effectiveSourceStatus === "live"
                ? "success"
                : effectiveSourceStatus === "partial"
                  ? "warning"
                  : "default"
            }
          >
            {effectiveSourceLabel}
          </Tag>
        </Space>
      </Space>

      {platformReachable && channelStatus === "connected" ? (
        <Alert
          showIcon
          type={effectiveSourceStatus === "live" ? "success" : effectiveSourceStatus === "partial" ? "warning" : "info"}
          message={effectiveSourceLabel}
          description={effectiveSourceMessage}
          action={!shouldShowRestrictedSource && sourceScope !== "sample" && effectiveSourceStatus !== "live" ? (
            <Button type="link" onClick={() => navigate("/admin/devices/gateway")}>前往接入网关</Button>
          ) : undefined}
        />
      ) : null}

      {devicesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="实时监控数据加载失败"
          description={getRequestErrorDescription(devicesQuery.error, "当前无法获取设备监控列表，请稍后重试。")}
          action={<Button size="small" onClick={() => void devicesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <StandardFilterCard
        key={sourceScope}
        title="监控筛选"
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
      </StandardFilterCard>

      {platformReachable && channelStatus === "disconnected" ? (
        <Alert
          showIcon
          type="warning"
          message="实时推送暂时断开"
          description="当前展示最近一次同步结果，系统正在自动重连实时通道。"
        />
      ) : null}

      <ProTable<DeviceItem & {
        signal_level?: number | null;
        reported_at?: string;
        alarm_info?: string;
		status_source?: string;
      }>
        rowKey="id"
        search={false}
        options={false}
        loading={devicesQuery.isLoading}
        headerTitle="设备监控列表"
        dataSource={devicesUnavailable ? [] : filteredItems}
        locale={{
          emptyText: devicesUnavailable
            ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
            : devicesQuery.isLoading
            ? "实时监控加载中"
            : <Empty description={accessRestricted ? "当前账号暂无可见的可监控设备" : "当前工作空间暂无可监控设备"} />,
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
            width: 150,
            render: (_, record) => renderMonitorStatus(record),
          },
          {
            title: "运行参数",
            dataIndex: "signal_level",
            width: 300,
            render: (_, record) => renderRunningParams(record, gatewayLabelMap),
          },
          {
            title: "告警信息",
            dataIndex: "alarm_info",
            width: 260,
            render: (_, record) => renderAlarmInfo(record.alarm_info),
          },
          {
            title: "状态时间",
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
