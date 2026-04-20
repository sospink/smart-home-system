import {
  LinkOutlined,
  PauseCircleOutlined,
  PlayCircleOutlined,
  RedoOutlined,
} from "@ant-design/icons";
import { ProCard, ProDescriptions, ProTable, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { App, Button, Empty, List, Space, Tag, Typography } from "antd";
import { useEffect, useMemo, useRef, useState } from "react";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { openAPIWebSocketSession, getAPIWebSocketDocument } from "../../services/api-platform";
import { useAuthStore } from "../../stores/auth-store";
import type { APIWebSocketChannel, APIWebSocketDebugSession } from "../../types/api";

interface WebSocketLogItem {
  id: string;
  eventType: string;
  timestamp: string;
  payloadText: string;
  status: "info" | "success" | "warning" | "error";
}

function formatJson(value: unknown) {
  return JSON.stringify(value, null, 2);
}

function buildSocketURL(connectionURL: string, token: string | null) {
  if (!token) {
    return connectionURL;
  }

  const separator = connectionURL.includes("?") ? "&" : "?";
  return `${connectionURL}${separator}token=${encodeURIComponent(token)}`;
}

// 合同第18条：WebSocket 接口页必须升级为可连接、可监听、可重连的在线监听台。
export function ApiWebSocketPage() {
  const { message } = App.useApp();
  const accessToken = useAuthStore((state) => state.accessToken);
  const socketRef = useRef<WebSocket | null>(null);

  const docQuery = useQuery({
    queryKey: ["api-platform", "websocket"],
    queryFn: getAPIWebSocketDocument,
  });

  const document = docQuery.data;
  const [selectedEntryId, setSelectedEntryId] = useState("");
  const [session, setSession] = useState<APIWebSocketDebugSession | null>(null);
  const [connectionStatus, setConnectionStatus] = useState<"idle" | "connecting" | "connected" | "disconnected" | "error">("idle");
  const [logs, setLogs] = useState<WebSocketLogItem[]>([]);
  const [rawPayload, setRawPayload] = useState("{}");
  const [isSessionSubmitting, setIsSessionSubmitting] = useState(false);

  const channels = document?.channels ?? [];
  const selectedChannel = useMemo(() => {
    return channels.find((item) => item.entry.id === selectedEntryId) ?? channels[0] ?? null;
  }, [channels, selectedEntryId]);

  useEffect(() => {
    if (!selectedEntryId && channels.length) {
      setSelectedEntryId(channels[0].entry.id);
    }
  }, [channels, selectedEntryId]);

  useEffect(() => {
    return () => {
      socketRef.current?.close();
      socketRef.current = null;
    };
  }, []);

  const appendLog = (payload: Omit<WebSocketLogItem, "id">) => {
    setLogs((currentValue) => [
      {
        id: `${Date.now()}-${Math.random().toString(16).slice(2)}`,
        ...payload,
      },
      ...currentValue,
    ].slice(0, 20));
  };

  const closeSocket = () => {
    if (socketRef.current) {
      socketRef.current.close();
      socketRef.current = null;
    }
  };

  const connectWebSocket = async (channel: APIWebSocketChannel) => {
    if (!channel) {
      return;
    }

    setIsSessionSubmitting(true);
    setConnectionStatus("connecting");
    try {
      const nextSession = await openAPIWebSocketSession({
        entry_id: channel.entry.id,
        action: "connect",
      });
      setSession(nextSession);
      closeSocket();

      const socket = new WebSocket(buildSocketURL(nextSession.connection_url, accessToken));
      socketRef.current = socket;

      socket.onopen = () => {
        setConnectionStatus("connected");
        appendLog({
          eventType: "system.open",
          timestamp: new Date().toLocaleString(),
          payloadText: formatJson({ message: nextSession.message, connection_url: nextSession.connection_url }),
          status: "success",
        });
        message.success("WebSocket 监听连接成功");
      };

      socket.onmessage = (event) => {
        setRawPayload(event.data);
        try {
          const parsedData = JSON.parse(event.data);
          appendLog({
            eventType: parsedData.eventType ?? parsedData.type ?? "unknown",
            timestamp: parsedData.timestamp ?? new Date().toLocaleString(),
            payloadText: formatJson(parsedData),
            status: "info",
          });
        } catch {
          appendLog({
            eventType: "raw.message",
            timestamp: new Date().toLocaleString(),
            payloadText: String(event.data),
            status: "warning",
          });
        }
      };

      socket.onerror = () => {
        setConnectionStatus("error");
        appendLog({
          eventType: "system.error",
          timestamp: new Date().toLocaleString(),
          payloadText: formatJson({ message: "WebSocket 连接发生异常，请检查登录态或连接地址。" }),
          status: "error",
        });
      };

      socket.onclose = () => {
        setConnectionStatus("disconnected");
        appendLog({
          eventType: "system.close",
          timestamp: new Date().toLocaleString(),
          payloadText: formatJson({ message: "WebSocket 连接已关闭。" }),
          status: "warning",
        });
      };
    } catch (error) {
      setConnectionStatus("error");
      message.error(error instanceof Error ? error.message : "创建 WebSocket 调试会话失败");
    } finally {
      setIsSessionSubmitting(false);
    }
  };

  const disconnectWebSocket = async () => {
    if (!selectedChannel) {
      return;
    }

    setIsSessionSubmitting(true);
    try {
      await openAPIWebSocketSession({
        entry_id: selectedChannel.entry.id,
        action: "disconnect",
      });
      closeSocket();
      setConnectionStatus("disconnected");
      setSession(null);
      message.success("WebSocket 调试会话已断开");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "关闭 WebSocket 调试会话失败");
    } finally {
      setIsSessionSubmitting(false);
    }
  };

  const handleReconnect = async () => {
    if (!selectedChannel) {
      return;
    }

    closeSocket();
    setLogs([]);
    setRawPayload("{}");
    await connectWebSocket(selectedChannel);
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "通道数量", value: channels.length, suffix: "个" }} />
        <StatisticCard statistic={{ title: "监听事件", value: logs.length, suffix: "条" }} />
        <StatisticCard statistic={{ title: "连接状态", value: connectionStatus, description: session?.heartbeat ?? document?.heartbeat ?? "-" }} />
        <StatisticCard statistic={{ title: "鉴权方式", value: "登录态继承", description: document?.auth_mode ?? "-" }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="28%" title="通道目录">
          <List
            rowKey={(item) => item.entry.id}
            locale={{ emptyText: docQuery.isLoading ? "通道目录加载中" : "暂无可监听通道" }}
            dataSource={channels}
            renderItem={(item) => (
              <List.Item
                className={`debugger-preset ${item.entry.id === selectedEntryId ? "debugger-preset--active" : ""}`}
                onClick={() => setSelectedEntryId(item.entry.id)}
              >
                <Space direction="vertical" size={10} style={{ width: "100%" }}>
                  <Typography.Text strong>{item.entry.name_zh}</Typography.Text>
                  <div className="debugger-preset__path-row">
                    <Typography.Text code className="debugger-preset__path-text">
                      {item.entry.channel}
                    </Typography.Text>
                    <Button
                      type="text"
                      size="small"
                      icon={<LinkOutlined />}
                      onClick={(event) => {
                        event.stopPropagation();
                        navigator.clipboard.writeText(item.entry.channel);
                        message.success("通道地址已复制");
                      }}
                    />
                  </div>
                  <Space size={[6, 6]} wrap className="debugger-preset__meta-row">
                    <Tag color="blue">WebSocket</Tag>
                    <Tag color={item.entry.status === "available" ? "success" : "default"}>
                      {item.entry.status === "available" ? "当前可调试" : "预留扩展"}
                    </Tag>
                  </Space>
                </Space>
              </List.Item>
            )}
          />
        </ProCard>

        <ProCard
          colSpan="72%"
          title="监听控制区"
          extra={
            <Space size={8} wrap>
              <Tag color={connectionStatus === "connected" ? "success" : connectionStatus === "error" ? "error" : "default"}>
                {connectionStatus}
              </Tag>
              <Button
                type="primary"
                icon={<PlayCircleOutlined />}
                loading={isSessionSubmitting}
                disabled={!selectedChannel || connectionStatus === "connecting"}
                onClick={() => selectedChannel && void connectWebSocket(selectedChannel)}
              >
                连接
              </Button>
              <Button
                icon={<PauseCircleOutlined />}
                loading={isSessionSubmitting}
                disabled={connectionStatus !== "connected" && connectionStatus !== "error"}
                onClick={() => void disconnectWebSocket()}
              >
                断开
              </Button>
              <Button icon={<RedoOutlined />} disabled={!selectedChannel} onClick={() => void handleReconnect()}>
                重连
              </Button>
            </Space>
          }
        >
          {selectedChannel ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <ProDescriptions
                column={1}
                dataSource={selectedChannel}
                columns={[
                  { title: "通道名称", render: () => selectedChannel.entry.name_zh },
                  { title: "连接地址", render: () => <HorizontalText value={selectedChannel.connection_url} copyable maxWidth="100%" /> },
                  { title: "保活说明", render: () => selectedChannel.heartbeat },
                  { title: "事件结构", render: () => selectedChannel.event_structure.join(" / ") },
                ]}
              />
              <ProCard title="接入说明">
                <ol className="api-platform-step-list">
                  {(document?.usage_steps ?? []).map((step) => (
                    <li key={step}>{step}</li>
                  ))}
                </ol>
              </ProCard>
              <CodePreview title="连接示例" code={selectedChannel.connection_example} language="javascript" />
              <ProCard title="在线监听区" extra={<Tag>{logs.length} 条事件</Tag>}>
                <Space direction="vertical" size={16} style={{ width: "100%" }}>
                  <ProTable<WebSocketLogItem>
                    rowKey="id"
                    search={false}
                    options={false}
                    pagination={false}
                    dataSource={logs}
                    locale={{ emptyText: connectionStatus === "connected" ? "已连接，等待事件到达" : "当前暂无监听事件" }}
                    scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
                    columns={[
                      { title: "事件类型", dataIndex: "eventType", width: 180, render: (_, record) => <HorizontalText value={record.eventType} strong maxWidth={150} /> },
                      { title: "接收时间", dataIndex: "timestamp", width: 180 },
                      { title: "状态", dataIndex: "status", width: 120, render: (_, record) => <Tag>{record.status}</Tag> },
                      {
                        title: "原始消息",
                        dataIndex: "payloadText",
                        width: 140,
                        fixed: "right",
                        render: (_, record) => (
                          <Button
                            type="link"
                            icon={<LinkOutlined />}
                            onClick={() => {
                              setRawPayload(record.payloadText);
                              message.success("已切换到所选事件的原始 JSON");
                            }}
                          >
                            查看 JSON
                          </Button>
                        ),
                      },
                    ]}
                  />
                  <CodePreview title="原始 JSON" code={rawPayload} language="json" minHeight={220} maxHeight={560} />
                </Space>
              </ProCard>
            </Space>
          ) : (
            <Empty description="请先选择一个通道" />
          )}
        </ProCard>
      </ProCard>
    </Space>
  );
}
