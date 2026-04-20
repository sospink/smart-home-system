import {
  DrawerForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Empty, Space, Tag, Typography, message } from "antd";

import { HorizontalText } from "../../components/common/horizontal-text";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import {
  getDeviceGatewayOverview,
  updateDeviceGateway,
} from "../../services/device-management";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceGatewayPayload, DeviceProtocolItem } from "../../types/api";

const gatewayStatusColor = {
  active: "success",
  inactive: "default",
  maintenance: "warning",
} as const;

const protocolStatusColor = {
  ready: "success",
  standby: "processing",
  offline: "default",
} as const;

// 合同第6、7条：设备接入网关页需展示主流协议、统一接入状态与网关配置。
export function DeviceGatewayPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const canManageGateway = hasPermission(user, "device.manage");

  const overviewQuery = useQuery({
    queryKey: ["device-gateway", "overview"],
    queryFn: getDeviceGatewayOverview,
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

  const overview = overviewQuery.data;
  const gateway = overview?.gateway;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "网关状态",
            value:
              gateway?.status === "active"
                ? "运行中"
                : gateway?.status === "maintenance"
                  ? "维护中"
                  : "已停用",
          }}
        />
        <StatisticCard
          statistic={{
            title: "主流协议数",
            value: overview?.protocols.length ?? 0,
            suffix: "种",
          }}
        />
        <StatisticCard
          statistic={{
            title: "在线设备数",
            value: gateway?.online_device_count ?? 0,
            suffix: "台",
          }}
        />
        <StatisticCard
          statistic={{
            title: "网关地址",
            value: gateway ? `${gateway.host}:${gateway.port}` : "-",
          }}
        />
      </div>

      <ProCard
        title="设备统一接入网关"
        extra={
          <Space size={8}>
            <Tag color="processing">协议接入</Tag>
            <Tag>{user?.workspace_name ?? "未选择工作空间"}</Tag>
          </Space>
        }
      >
        {overviewQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="设备接入网关加载失败"
            description={getRequestErrorDescription(overviewQuery.error, "当前工作空间下的网关信息暂时不可用。")}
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
              当前页面统一展示 Zigbee、WiFi、BLE、MQTT 等主流协议接入状态，并支持保存统一接入网关配置。
            </Typography.Text>
            <Typography.Text type="secondary">
              最近心跳：{gateway?.last_heartbeat_at ? new Date(gateway.last_heartbeat_at).toLocaleString("zh-CN") : "-"}
            </Typography.Text>
          </Space>
          {gateway ? (
            <DrawerForm<DeviceGatewayPayload>
              title="编辑设备接入网关"
              trigger={
                <Button
                  type="primary"
                  loading={updateMutation.isPending}
                  disabled={!canManageGateway}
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
                description: gateway.description,
              }}
              onFinish={async (values) => {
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
              <ProFormText
                name="port"
                label="接入端口"
                rules={[{ required: true, message: "请输入接入端口" }]}
              />
              <ProFormSelect
                name="status"
                label="网关状态"
                options={[
                  { label: "运行中", value: "active" },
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
        dataSource={overview?.protocols ?? []}
        locale={{
          emptyText: overviewQuery.isLoading ? "设备接入网关加载中" : <Empty description="当前工作空间暂无协议接入数据" />,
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
            title: "当前状态",
            dataIndex: "status",
            width: 120,
            render: (_, record) => (
              <Tag color={protocolStatusColor[record.status]}>
                {record.status === "ready"
                  ? "可接入"
                  : record.status === "standby"
                    ? "待联调"
                    : "未启用"}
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
            title: "在线设备数",
            dataIndex: "connected_device_count",
            width: 120,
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
          <ProCard title="统一接入能力说明" colSpan="58%">
            <Space direction="vertical" size={8}>
              <Typography.Text strong>
                {gateway.protocol_summary}
              </Typography.Text>
              <Typography.Text type="secondary">
                网关负责统一设备认证、主题订阅、状态同步与控制指令转发，后续真实设备接入阶段可继续挂接 EMQX 与 Zigbee2MQTT。
              </Typography.Text>
            </Space>
          </ProCard>
          <ProCard title="网关运行态" colSpan="42%">
            <Space direction="vertical" size={8}>
              <Tag color={gatewayStatusColor[gateway.status]}>
                {gateway.status === "active"
                  ? "运行中"
                  : gateway.status === "maintenance"
                    ? "维护中"
                    : "已停用"}
              </Tag>
              <Typography.Text type="secondary">
                总设备数：{gateway.total_device_count} 台
              </Typography.Text>
              <Typography.Text type="secondary">
                在线设备：{gateway.online_device_count} 台
              </Typography.Text>
            </Space>
          </ProCard>
        </ProCard>
      ) : null}
    </Space>
  );
}
