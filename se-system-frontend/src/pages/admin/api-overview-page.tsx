import {
  ApiOutlined,
  ReadOutlined,
  SendOutlined,
  ThunderboltOutlined,
  WifiOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Button, Empty, List, Space, Tag, Typography } from "antd";
import { useNavigate } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import { getAPIPlatformOverview } from "../../services/api-platform";

const quickActions = [
  { path: "/admin/api/rest", label: "RESTful接口文档", icon: <ReadOutlined /> },
  { path: "/admin/api/websocket", label: "WebSocket在线监听台", icon: <ThunderboltOutlined /> },
  { path: "/admin/api/mqtt", label: "MQTT平台内调试台", icon: <WifiOutlined /> },
  { path: "/admin/api/docs", label: "统一文档中心", icon: <ApiOutlined /> },
  { path: "/admin/api/debugger", label: "API在线调试工具", icon: <SendOutlined /> },
];

// 合同第4条：API 开放平台总览页用于汇总真实能力、调试入口和最近联调动作。
export function ApiOverviewPage() {
  const navigate = useNavigate();
  const overviewQuery = useQuery({
    queryKey: ["api-platform", "overview"],
    queryFn: getAPIPlatformOverview,
  });

  const overview = overviewQuery.data;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "REST接口数量", value: overview?.rest_endpoint_count ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "WebSocket事件", value: overview?.websocket_event_count ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "MQTT主题", value: overview?.mqtt_topic_count ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "文档章节", value: overview?.doc_section_count ?? 0, suffix: "节" }} />
      </div>

      <div className="table-summary">
        <StatisticCard statistic={{ title: "当前可用能力", value: overview?.available_count ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "预留扩展能力", value: overview?.planned_count ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "调试入口", value: "在线联调", description: overview?.debugger_path ?? "-" }} />
        <StatisticCard statistic={{ title: "最近调试动作", value: overview?.recent_debug_actions.length ?? 0, suffix: "条" }} />
      </div>

      <ProCard title="开放架构说明">
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Typography.Text type="secondary">
            当前 API 开放平台已统一覆盖 REST 真调试、WebSocket 在线监听、MQTT 平台内调试、统一文档中心与注册中心驱动目录能力，后续硬件接入阶段仅升级执行器，不推翻页面结构。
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
              <Typography.Text type="secondary">MQTT Broker</Typography.Text>
              <HorizontalText value={overview?.mqtt_broker_url} maxWidth="100%" copyable strong />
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

      <ProCard title="最近调试动作">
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
          <Empty description="当前还没有 API 平台调试动作记录" />
        )}
      </ProCard>
    </Space>
  );
}
