import {
  ApiOutlined,
  DownloadOutlined,
  ReadOutlined,
  SendOutlined,
  ThunderboltOutlined,
  WifiOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Dropdown, Empty, List, Space, Tag, Typography } from "antd";
import { useState, useSyncExternalStore } from "react";
import { useNavigate } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { exportAPIPlatformCatalog, getAPIPlatformOverview } from "../../services/api-platform";

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(url);
}

const quickActions = [
  { path: "/admin/api/rest", label: "RESTful接口文档", icon: <ReadOutlined /> },
  { path: "/admin/api/websocket", label: "WebSocket在线监听台", icon: <ThunderboltOutlined /> },
  { path: "/admin/api/mqtt", label: "MQTT接口文档", icon: <WifiOutlined /> },
  { path: "/admin/api/docs", label: "统一文档中心", icon: <ApiOutlined /> },
  { path: "/admin/api/debugger", label: "API在线调试工具", icon: <SendOutlined /> },
];

// 合同第4条：API 开放平台总览页用于汇总真实能力、调试入口和最近联调动作。
export function ApiOverviewPage() {
  const { message } = App.useApp();
  const navigate = useNavigate();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [exportingFormat, setExportingFormat] = useState<"json" | "csv" | null>(null);
  const overviewQuery = useQuery({
    queryKey: ["api-platform", "overview"],
    queryFn: getAPIPlatformOverview,
    enabled: platformReachable,
  });

  const overviewUnavailable = !platformReachable || overviewQuery.isError;
  const overview = overviewUnavailable ? undefined : overviewQuery.data;

  const handleExportCatalog = async (format: "json" | "csv") => {
    if (overviewUnavailable || !overview) {
      message.warning("平台服务暂不可达，当前无法导出接口清单");
      return;
    }
    setExportingFormat(format);
    try {
      const response = await exportAPIPlatformCatalog(format);
      downloadBlob(response.data, `api-platform-catalog.${format}`);
      message.success(`接口清单 ${format.toUpperCase()} 导出成功`);
    } catch (error) {
      message.error(getRequestErrorDescription(error, "接口清单导出失败"));
    } finally {
      setExportingFormat(null);
    }
  };

  return (
    <Space className="api-platform-page" direction="vertical" size={16} style={{ width: "100%" }}>
      {overviewQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="API 平台总览加载失败"
          description={getRequestErrorDescription(overviewQuery.error, "当前无法读取 API 注册中心与运行状态。")}
          action={<Button onClick={() => void overviewQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <div className="table-summary">
        <StatisticCard statistic={{ title: "REST接口数量", value: overview?.rest_endpoint_count ?? "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "WebSocket事件", value: overview?.websocket_event_count ?? "-", suffix: "项" }} />
        <StatisticCard statistic={{ title: "MQTT主题", value: overview?.mqtt_topic_count ?? "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "文档章节", value: overview?.doc_section_count ?? "-", suffix: "节" }} />
      </div>

      <div className="table-summary">
        <StatisticCard statistic={{ title: "当前可用能力", value: overview?.available_count ?? "-", suffix: "项" }} />
        <StatisticCard statistic={{ title: "预留扩展能力", value: overview?.planned_count ?? "-", suffix: "项" }} />
        <StatisticCard statistic={{ title: "调试入口", value: "在线联调", description: overview?.debugger_path ?? "-" }} />
        <StatisticCard statistic={{ title: "最近调试动作", value: overview ? overview.recent_debug_actions.length : "-", suffix: "条" }} />
      </div>

      <ProCard
        title="开放架构说明"
        extra={(
          <Dropdown
            trigger={["click"]}
            menu={{
              items: [
                { key: "json", label: "导出 JSON" },
                { key: "csv", label: "导出 CSV" },
              ],
              onClick: ({ key }) => void handleExportCatalog(key as "json" | "csv"),
            }}
            disabled={overviewUnavailable || overviewQuery.isLoading || !overview || exportingFormat !== null}
          >
            <Button icon={<DownloadOutlined />} loading={exportingFormat !== null}>
              导出接口清单
            </Button>
          </Dropdown>
        )}
      >
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Typography.Text type="secondary">
            当前 API 开放平台统一覆盖 REST 调试、WebSocket 在线监听、MQTT Topic、统一文档中心与注册中心目录；MQTT 执行状态以实时 Broker 探测结果为准。
          </Typography.Text>
          <div className="api-platform-meta-grid">
            <div className="api-platform-meta-card">
              <Typography.Text type="secondary">API基础地址</Typography.Text>
              <HorizontalText value={overview?.api_base_url} maxWidth="100%" copyable strong />
            </div>
            <div className="api-platform-meta-card">
              <Typography.Text type="secondary">WebSocket通道</Typography.Text>
              <HorizontalText value={overview?.websocket_url} maxWidth="100%" copyable strong />
            </div>
            <div className="api-platform-meta-card">
              <Typography.Text type="secondary">MQTT执行状态</Typography.Text>
              <HorizontalText value={overview?.mqtt_execution_status ?? "检查中"} maxWidth="100%" strong />
            </div>
          </div>
        </Space>
      </ProCard>

      <ProCard title="能力入口">
        <div className="api-platform-action-grid">
          {quickActions.map((item) => (
            <Button key={item.path} size="large" icon={item.icon} onClick={() => navigate(item.path)}>
              {item.label}
            </Button>
          ))}
        </div>
      </ProCard>

      <ProCard title="最近调试动作" loading={overviewQuery.isLoading && !overviewUnavailable}>
        {(overview?.recent_debug_actions ?? []).length ? (
          <List
            dataSource={overview?.recent_debug_actions ?? []}
            renderItem={(item) => (
              <List.Item>
                <Space direction="vertical" size={6} style={{ width: "100%" }}>
                  <Space size={8} wrap>
                    <Tag color={item.status_code >= 200 && item.status_code < 300 ? "success" : "error"}>{item.status_code}</Tag>
                    <Typography.Text strong>{item.action}</Typography.Text>
                    <HorizontalText value={item.path} maxWidth={420} copyable />
                  </Space>
                  <Typography.Text type="secondary">{item.created_at}</Typography.Text>
                </Space>
              </List.Item>
            )}
          />
        ) : (
          <Empty description={overviewUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "当前还没有 API 平台调试动作记录"} />
        )}
      </ProCard>
    </Space>
  );
}
