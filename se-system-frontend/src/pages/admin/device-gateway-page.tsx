import {
  DrawerForm,
  ProCard,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Select, Space, Tag, Typography } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";
import { useNavigate } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import {
  discoverDeviceGateway,
  createDeviceGateway,
  getDeviceGatewayOverview,
  listDeviceGatewayEvents,
  listDeviceGateways,
  syncDeviceGateway,
  updateDeviceGateway,
} from "../../services/device-management";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceGatewayEventItem, DeviceGatewayItem, DeviceGatewayPayload, DeviceProtocolItem } from "../../types/api";

const gatewayStatusColor = {
  active: "success",
  inactive: "default",
  maintenance: "warning",
} as const;

const protocolStatusColor = {
  ready: "success",
  standby: "warning",
  offline: "default",
} as const;

function protocolStatusLabel(protocol: DeviceProtocolItem) {
  if (protocol.status === "ready") {
    return protocol.code === "home-assistant" ? "已接入·当前可达" : "可执行";
  }
  if (protocol.status === "standby") {
    return protocol.configured ? "已配置·待现场联调" : "待现场联调";
  }
  if (protocol.configured) {
    return protocol.field_access_ready ? "已接入·当前不可达" : "已配置·当前不可用";
  }
  return "未接入";
}

const eventStatusColor: Record<string, string> = {
  success: "success",
  failed: "error",
};

const eventTypeLabel: Record<string, string> = {
  config_update: "配置更新",
  discover: "设备发现",
  sync: "状态同步",
  telemetry: "遥测入库",
  control: "远程控制",
};

const capabilityLabel: Record<string, string> = {
  discover: "设备发现",
  control: "远程控制",
  telemetry: "状态采集",
};

function isRealGateway(gateway: DeviceGatewayItem) {
	return gateway.field_access_ready;
}

function gatewayAddress(gateway: DeviceGatewayItem) {
  return `${gateway.host}:${gateway.port}`;
}

// 合同第6、7条：设备接入网关页需展示主流协议、统一接入状态与网关配置。
export function DeviceGatewayPage() {
  const queryClient = useQueryClient();
  const { message } = App.useApp();
  const navigate = useNavigate();
  const [selectedGatewayCode, setSelectedGatewayCode] = useState<string>();
  const user = useAuthStore((state) => state.user);
  const canManageGateway = hasPermission(user, "device.manage");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const gatewaysQuery = useQuery({
    queryKey: ["device-gateway", "list"],
    queryFn: listDeviceGateways,
    enabled: platformReachable,
  });

  const gatewaysUnavailable = !platformReachable || gatewaysQuery.isError;

  const gateways = useMemo(
    () => [...(gatewaysUnavailable ? [] : gatewaysQuery.data ?? [])]
      .sort((left, right) => Number(isRealGateway(right)) - Number(isRealGateway(left))),
    [gatewaysQuery.data, gatewaysUnavailable],
  );
  const activeGatewayCode = selectedGatewayCode ?? gateways[0]?.gateway_code;

  const overviewQuery = useQuery({
    queryKey: ["device-gateway", "overview", activeGatewayCode],
    queryFn: () => getDeviceGatewayOverview(activeGatewayCode as string),
    enabled: platformReachable && Boolean(activeGatewayCode),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      gatewayId,
      payload,
    }: {
      gatewayId: number;
      payload: DeviceGatewayPayload;
    }) => updateDeviceGateway(gatewayId, payload),
    onSuccess: () => {
      message.success("保存设备接入网关成功");
      void queryClient.invalidateQueries({ queryKey: ["device-gateway"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "保存设备接入网关失败")),
  });

  const createMutation = useMutation({
    mutationFn: createDeviceGateway,
    onSuccess: (result) => {
      message.success("创建设备接入网关成功");
      setSelectedGatewayCode(result.gateway.gateway_code);
      void queryClient.invalidateQueries({ queryKey: ["device-gateway"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "创建设备接入网关失败")),
  });

  const eventsQuery = useQuery({
    queryKey: ["device-gateway", "events", overviewQuery.data?.gateway.gateway_code],
    queryFn: () => listDeviceGatewayEvents(overviewQuery.data?.gateway.gateway_code, 20),
    enabled: platformReachable && !overviewQuery.isError && Boolean(overviewQuery.data?.gateway.gateway_code),
  });

  const discoverMutation = useMutation({
    mutationFn: (gatewayCode: string) => discoverDeviceGateway(gatewayCode),
    onSuccess: (result) => {
      message.success(`发现 ${result.discovered_count} 条实体，新增 ${result.created_count} 条，更新 ${result.updated_count} 条`);
      void queryClient.invalidateQueries({ queryKey: ["device-gateway"] });
      void queryClient.invalidateQueries({ queryKey: ["device-list"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "执行设备自动发现失败")),
  });

  const syncMutation = useMutation({
    mutationFn: (gatewayCode: string) => syncDeviceGateway(gatewayCode),
    onSuccess: (result) => {
      const summary = `同步 ${result.updated_device_count} 条实体，写入 ${result.telemetry_count} 条遥测数据`;
      if (result.status === "partial_success") {
        message.warning(`${summary}；状态失败 ${result.failed_device_count} 条，遥测失败 ${result.failed_telemetry_count} 条`);
      } else {
        message.success(summary);
      }
      void queryClient.invalidateQueries({ queryKey: ["device-gateway"] });
      void queryClient.invalidateQueries({ queryKey: ["device-list"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "同步设备状态失败")),
  });

  const overviewUnavailable = gatewaysUnavailable || overviewQuery.isError;
  const eventsUnavailable = !platformReachable || eventsQuery.isError || overviewUnavailable;
  const overview = overviewUnavailable ? undefined : overviewQuery.data;
  const gateway = overview?.gateway;
  const overviewLoading = platformReachable && (gatewaysQuery.isLoading
    || (Boolean(activeGatewayCode) && overviewQuery.isLoading));
  const gatewayWriteActionsDisabled = !canManageGateway || !platformReachable || gatewaysUnavailable;
  const homeAssistantDriver = overview?.protocols.find((item) => item.code === "home-assistant");
	const currentDriver = overview?.protocols.find((item) => item.code === gateway?.driver_type);
	const canDiscoverGateway = Boolean(currentDriver?.field_access_ready && currentDriver.capabilities.includes("discover"));
	const canSyncGateway = Boolean(currentDriver?.field_access_ready && currentDriver.capabilities.includes("telemetry"));

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "配置状态",
            value: overviewLoading || overviewUnavailable
              ? "-"
              : gateway?.status === "active"
                ? "已启用"
                : gateway?.status === "maintenance"
                  ? "维护中"
                  : gateway
                    ? "已停用"
                    : "-",
          }}
        />
        <StatisticCard
          statistic={{
            title: "主流协议数",
            value: overviewLoading || overviewUnavailable ? "-" : (overview?.protocols.length ?? 0),
            suffix: overviewLoading || overviewUnavailable ? undefined : "种",
          }}
        />
        <StatisticCard
          statistic={{
            title: gateway && !isRealGateway(gateway) ? "平台样例记录" : "最近同步在线实体",
            value: overviewLoading || overviewUnavailable
              ? "-"
              : gateway && !isRealGateway(gateway)
                ? gateway.total_device_count
                : (gateway?.online_device_count ?? 0),
            suffix: overviewLoading || overviewUnavailable ? undefined : "条",
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前网关地址",
            value: overviewLoading || overviewUnavailable ? "-" : gateway ? gatewayAddress(gateway) : "-",
            valueStyle: { fontSize: 16, whiteSpace: "nowrap" },
          }}
        />
      </div>

      {gatewaysQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="接入网关清单加载失败"
          description={getRequestErrorDescription(gatewaysQuery.error, "当前无法获取接入网关清单，请稍后重试。")}
          action={<Button size="small" onClick={() => void gatewaysQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProTable<DeviceGatewayItem>
        rowKey="id"
        search={false}
        options={false}
        loading={gatewaysQuery.isLoading}
        headerTitle="接入网关清单"
        dataSource={gatewaysUnavailable ? [] : gateways}
        locale={{
          emptyText: gatewaysUnavailable
            ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="平台服务暂不可达，正在等待自动恢复" />
            : gatewaysQuery.isLoading
            ? "设备接入网关加载中"
            : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前账号暂无可见的接入网关" />,
        }}
        pagination={false}
        rowClassName={(record) => record.gateway_code === activeGatewayCode ? "ant-table-row-selected" : ""}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "接入性质",
            key: "source_kind",
            width: 130,
            render: (_, record) => (
              <Tag color={isRealGateway(record) ? "success" : "default"}>
                {isRealGateway(record) ? "真实接入" : "平台样例"}
              </Tag>
            ),
          },
          {
            title: "网关名称",
            dataIndex: "name",
            width: 240,
            render: (_, record) => (
              <Space direction="vertical" size={0}>
                <Typography.Text strong>{record.name}</Typography.Text>
                <Typography.Text type="secondary" copyable>{record.gateway_code}</Typography.Text>
              </Space>
            ),
          },
          {
            title: "接入地址",
            key: "address",
            width: 250,
            render: (_, record) => <Typography.Text copyable>{gatewayAddress(record)}</Typography.Text>,
          },
          {
            title: "接入驱动",
            dataIndex: "driver_type",
            width: 180,
            render: (_, record) => (
              <Space direction="vertical" size={0}>
                <Typography.Text>{record.driver_type}</Typography.Text>
                <Typography.Text type="secondary">{record.driver_version}</Typography.Text>
              </Space>
            ),
          },
          {
            title: "绑定实体数",
            key: "device_count",
            width: 210,
            render: (_, record) => isRealGateway(record)
              ? `最近同步在线 ${record.online_device_count} / 共 ${record.total_device_count} 条`
              : `${record.total_device_count} 条样例记录`,
          },
          {
            title: "配置状态",
            dataIndex: "status",
            width: 100,
            render: (_, record) => (
              <Tag color={gatewayStatusColor[record.status]}>
                {record.status === "active" ? "已启用" : record.status === "maintenance" ? "维护中" : "已停用"}
              </Tag>
            ),
          },
          {
            title: "操作",
            key: "option",
            width: 180,
            fixed: "right",
            render: (_, record) => (
              <Space size={4}>
                <Button type="link" onClick={() => setSelectedGatewayCode(record.gateway_code)}>查看网关</Button>
                <Button
                  type="link"
                  onClick={() => navigate(`/admin/devices/list?source=${isRealGateway(record) ? "real" : "sample"}&gatewayCode=${record.gateway_code}`)}
                >
                  查看设备
                </Button>
              </Space>
            ),
          },
        ]}
      />

      <ProCard title="当前网关详情" loading={overviewLoading}>
          <Space size={[8, 8]} wrap style={{ width: "100%", marginBottom: 16 }}>
            {gateway ? <Tag color={isRealGateway(gateway) ? "success" : "default"}>{isRealGateway(gateway) ? "真实接入" : "平台样例"}</Tag> : null}
            <Select
              style={{ width: 400 }}
              value={activeGatewayCode}
              loading={gatewaysQuery.isLoading}
              disabled={gatewaysUnavailable}
              options={gateways.map((item) => ({
                label: `${isRealGateway(item) ? "[真实接入]" : "[平台样例]"} ${item.name} · ${gatewayAddress(item)}`,
                value: item.gateway_code,
              }))}
              onChange={setSelectedGatewayCode}
              placeholder="选择接入网关"
            />
            {gateway ? (
              <>
                <Button
                  disabled={gatewayWriteActionsDisabled || overviewUnavailable || !canDiscoverGateway}
                  loading={discoverMutation.isPending}
				  title={!canDiscoverGateway ? "当前网关待接入现场发现执行器" : undefined}
                  onClick={() => discoverMutation.mutate(gateway.gateway_code)}
                >
                  发现设备
                </Button>
                <Button
                  disabled={gatewayWriteActionsDisabled || overviewUnavailable || !canSyncGateway}
                  loading={syncMutation.isPending}
				  title={!canSyncGateway ? "当前网关待接入现场同步执行器" : undefined}
                  onClick={() => syncMutation.mutate(gateway.gateway_code)}
                >
                  同步状态
                </Button>
              </>
            ) : null}
            <DrawerForm<DeviceGatewayPayload>
              title="新增设备接入网关"
              trigger={
                <Button disabled={gatewayWriteActionsDisabled} loading={createMutation.isPending}>
                  新增网关
                </Button>
              }
              width={520}
              initialValues={{
                status: "active",
                port: 8123,
                driver_type: "home-assistant",
                config_json: '{"include_entities":["light.xiaomi_cn_2142280092_btlm2_s_2_light"]}',
              }}
              onFinish={async (values) => {
                if (!platformReachable) {
                  message.warning("平台服务暂不可达，当前无法新增网关");
                  return false;
                }
                await createMutation.mutateAsync(values);
                return true;
              }}
            >
              <ProFormText
                name="gateway_code"
                label="网关编码"
                rules={[
                  { required: true, message: "请输入网关编码" },
                  { pattern: /^[a-z0-9-]+$/, message: "仅支持小写字母、数字和连字符" },
                ]}
                placeholder="ha-training-room-a"
              />
              <ProFormText name="name" label="网关名称" rules={[{ required: true, message: "请输入网关名称" }]} />
              <ProFormText
                name="host"
                label="Home Assistant 地址"
                rules={[{ required: true, message: "请输入 Home Assistant 地址" }]}
                placeholder="http://192.168.251.190"
              />
              <ProFormDigit
                name="port"
                label="接入端口"
                min={1}
                max={65535}
                fieldProps={{ precision: 0 }}
                rules={[{ required: true, message: "请输入接入端口" }]}
              />
              <ProFormSelect
                name="driver_type"
                label="接入驱动"
                rules={[{ required: true, message: "请选择接入驱动" }]}
                options={[{ label: "Home Assistant 真实接入", value: "home-assistant" }]}
              />
              <ProFormTextArea
                name="config_json"
                label="实体筛选 JSON"
                fieldProps={{ autoSize: { minRows: 5, maxRows: 10 } }}
                tooltip="只写实体或域名筛选，禁止填写长期访问令牌。"
              />
              <ProFormSelect
                name="status"
                label="配置状态"
                options={[
                  { label: "已启用", value: "active" },
                  { label: "维护中", value: "maintenance" },
                  { label: "已停用", value: "inactive" },
                ]}
              />
              <ProFormTextArea name="description" label="网关说明" />
            </DrawerForm>
            <Tag color="processing">协议接入</Tag>
            <Tag>{user?.workspace_name ?? "未选择工作空间"}</Tag>
          </Space>
        {overviewQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="设备接入网关加载失败"
            description={getRequestErrorDescription(overviewQuery.error, "当前工作空间下的网关信息暂时不可用。")}
            action={<Button size="small" onClick={() => void overviewQuery.refetch()}>重新加载</Button>}
          />
        ) : null}
        {gateway?.driver_type === "home-assistant" ? (
          <Alert
            showIcon
            type={homeAssistantDriver?.status === "ready" ? "success" : "warning"}
            message={homeAssistantDriver?.status === "ready" ? "Home Assistant 当前可连接" : "Home Assistant 当前不可连接"}
            description={homeAssistantDriver?.last_error || "网关鉴权与状态读取正常。"}
            style={{ marginBottom: 16 }}
          />
        ) : null}
        <Space
          style={{ width: "100%", justifyContent: "space-between" }}
          align="start"
        >
          <Space direction="vertical" size={8}>
            <Typography.Text strong>
              {gateway?.name ?? "全屋设备统一接入网关"}
            </Typography.Text>
              <Typography.Text type="secondary">
                最近成功同步/操作：{gateway?.last_heartbeat_at ? new Date(gateway.last_heartbeat_at).toLocaleString("zh-CN") : "-"}
              </Typography.Text>
              {gateway?.driver_type === "home-assistant" ? (
                <Typography.Text type="secondary">
                  实时探测时间：{homeAssistantDriver?.last_heartbeat_at ? new Date(homeAssistantDriver.last_heartbeat_at).toLocaleString("zh-CN") : "-"}
                </Typography.Text>
              ) : null}
              <Typography.Text type="secondary">
                当前驱动：{gateway?.driver_type || "-"} / {gateway?.driver_version || "待接入真实驱动"}
              </Typography.Text>
          </Space>
          {gateway ? (
            <DrawerForm<DeviceGatewayPayload>
              title="编辑设备接入网关"
              trigger={
                <Button
                  type="primary"
                  loading={updateMutation.isPending}
                  disabled={gatewayWriteActionsDisabled || overviewUnavailable}
                >
                  编辑网关配置
                </Button>
              }
              width={480}
              initialValues={{
                name: gateway.name,
                status: gateway.status,
                host: gateway.host,
                port: gateway.port,
                driver_type: gateway.driver_type,
                config_json: gateway.config_json,
                description: gateway.description,
              }}
              onFinish={async (values) => {
                if (!platformReachable) {
                  message.warning("平台服务暂不可达，当前无法保存网关配置");
                  return false;
                }
                await updateMutation.mutateAsync({
                  gatewayId: gateway.id,
                  payload: values,
                });
                return true;
              }}
            >
              <ProFormText
                name="name"
                label="网关名称"
                rules={[{ required: true, message: "请输入网关名称" }]}
              />
              <ProFormText
                name="host"
                label="网关地址"
                rules={[{ required: true, message: "请输入网关地址" }]}
              />
              <ProFormDigit
                name="port"
                label="接入端口"
                min={1}
                max={65535}
                fieldProps={{ precision: 0 }}
                rules={[{ required: true, message: "请输入接入端口" }]}
              />
              <ProFormSelect
                name="driver_type"
                label="接入驱动"
                rules={[{ required: true, message: "请选择接入驱动" }]}
                options={[
                  { label: "Home Assistant 真实接入", value: "home-assistant" },
                  { label: "MQTT 平台适配", value: "mqtt-core" },
                  { label: "Zigbee 桥接适配", value: "zigbee-bridge" },
                  { label: "WiFi 设备适配", value: "wifi-hub" },
                ]}
              />
              <ProFormTextArea
                name="config_json"
                label="实体筛选 JSON"
                fieldProps={{ autoSize: { minRows: 5, maxRows: 10 } }}
                tooltip="Home Assistant 可配置 include_entities、include_domains、exclude_entities；禁止填写长期访问令牌。"
                placeholder={'{"include_entities":["light.example"]}'}
              />
              <ProFormSelect
                name="status"
                label="配置状态"
                options={[
                  { label: "已启用", value: "active" },
                  { label: "维护中", value: "maintenance" },
                  { label: "已停用", value: "inactive" },
                ]}
              />
              <ProFormTextArea name="description" label="网关说明" />
            </DrawerForm>
          ) : null}
        </Space>
      </ProCard>

      <ProTable<DeviceProtocolItem>
        rowKey="code"
        search={false}
        options={false}
        loading={overviewQuery.isLoading}
        headerTitle="主流智能家居通信协议"
        dataSource={overviewUnavailable ? [] : overview?.protocols ?? []}
        locale={{
          emptyText: overviewUnavailable
            ? <Empty description="平台服务暂不可达，协议接入数据已隐藏" />
            : overviewQuery.isLoading
              ? "设备接入网关加载中"
              : <Empty description="当前工作空间暂无协议接入数据" />,
        }}
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "协议名称",
            dataIndex: "name",
            width: 140,
            render: (_, record) => <HorizontalText value={record.name} strong maxWidth={120} />,
          },
          {
            title: "协议编码",
            dataIndex: "code",
            width: 140,
            render: (_, record) => <HorizontalText value={record.code} maxWidth={120} copyable />,
          },
          {
            title: "驱动状态",
            dataIndex: "status",
            width: 180,
            render: (_, record) => (
              <Tag color={record.configured && record.status === "offline" ? "error" : protocolStatusColor[record.status]}>
                {protocolStatusLabel(record)}
              </Tag>
            ),
          },
          {
            title: "版本",
            dataIndex: "version",
            width: 170,
            render: (_, record) => <HorizontalText value={record.version} maxWidth={150} />,
          },
          {
            title: "默认端口",
            dataIndex: "default_port",
            width: 120,
          },
          {
            title: "绑定实体数",
            dataIndex: "connected_device_count",
            width: 120,
          },
          {
            title: "驱动能力",
            dataIndex: "capabilities",
            width: 220,
            render: (_, record) => (
              <Space size={[4, 4]} wrap>
                {record.capabilities.map((item) => (
                  <Tag key={item}>{capabilityLabel[item] ?? item}</Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "协议说明",
            dataIndex: "description",
            width: 280,
            render: (_, record) => <HorizontalText value={record.description} maxWidth={260} />,
          },
        ]}
      />

      {gateway ? (
        <ProCard split="vertical">
          <ProCard title="接入能力" colSpan="58%">
            <Space direction="vertical" size={8}>
              <Typography.Text strong>
                {gateway.protocol_summary}
              </Typography.Text>
            </Space>
          </ProCard>
          <ProCard title="网关运行态" colSpan="42%">
            <Space direction="vertical" size={8}>
              <Tag color={gatewayStatusColor[gateway.status]}>
                {gateway.status === "active"
                  ? "已启用"
                  : gateway.status === "maintenance"
                    ? "维护中"
                    : "已停用"}
              </Tag>
              <Typography.Text type="secondary">
                已绑定实体：{gateway.total_device_count} 条
              </Typography.Text>
              <Typography.Text type="secondary">
                {isRealGateway(gateway)
                  ? `最近同步在线实体：${gateway.online_device_count} 条`
                  : `平台样例记录：${gateway.total_device_count} 条`}
              </Typography.Text>
            </Space>
          </ProCard>
        </ProCard>
      ) : null}

      <ProTable<DeviceGatewayEventItem>
        rowKey="id"
        search={false}
        options={false}
        loading={eventsQuery.isLoading}
        headerTitle={
          <Space size={8}>
            <span>设备接入事件</span>
            <Tag>历史审计记录</Tag>
          </Space>
        }
        dataSource={eventsUnavailable ? [] : eventsQuery.data ?? []}
        locale={{
          emptyText: eventsUnavailable
            ? <Empty description="平台服务暂不可达，接入事件已隐藏" />
            : eventsQuery.isLoading
              ? "设备接入事件加载中"
              : <Empty description="当前网关暂无接入事件" />,
        }}
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "事件类型",
            dataIndex: "event_type",
            width: 120,
            render: (_, record) => <Tag>{eventTypeLabel[record.event_type] ?? record.event_type}</Tag>,
          },
          {
            title: "状态",
            dataIndex: "status",
            width: 100,
            render: (_, record) => (
              <Tag color={eventStatusColor[record.status] ?? "default"}>
                {record.status === "success" ? "成功" : record.status === "failed" ? "失败" : record.status}
              </Tag>
            ),
          },
          {
            title: "驱动",
            dataIndex: "driver_code",
            width: 150,
            render: (_, record) => <HorizontalText value={record.driver_code} maxWidth={130} />,
          },
          {
            title: "协议",
            dataIndex: "protocol_type",
            width: 120,
          },
          {
            title: "设备",
            dataIndex: "device_product_key",
            width: 180,
            render: (_, record) => <HorizontalText value={record.device_product_key || "-"} maxWidth={160} copyable />,
          },
          {
            title: "事件说明",
            dataIndex: "message",
            width: 180,
            render: (_, record) => <HorizontalText value={record.message} maxWidth={160} />,
          },
          {
            title: "详情",
            dataIndex: "detail",
            width: 300,
            render: (_, record) => <HorizontalText value={record.detail || "-"} maxWidth={280} />,
          },
          {
            title: "发生时间",
            dataIndex: "created_at",
            width: 190,
            render: (_, record) => new Date(record.created_at).toLocaleString("zh-CN"),
          },
        ]}
      />
    </Space>
  );
}
