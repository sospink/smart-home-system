import {
  LinkOutlined,
  PauseCircleOutlined,
  PlayCircleOutlined,
  RedoOutlined,
  SendOutlined,
} from "@ant-design/icons";
import { ProCard, ProTable, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Descriptions, Empty, Input, List, Select, Space, Tag, Typography } from "antd";
import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { copyTextToClipboard } from "../../lib/clipboard";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { openAPIWebSocketSession, getAPIWebSocketDocument } from "../../services/api-platform";
import { useAuthStore } from "../../stores/auth-store";
import type { APIWebSocketChannel, APIWebSocketDebugSession } from "../../types/api";

interface WebSocketLogItem {
  id: string;
  direction: "上行" | "下行" | "系统";
  eventType: string;
  timestamp: string;
  payloadText: string;
  status: "info" | "success" | "warning" | "error";
}

type OutboundMessageType = "subscribe_device_status" | "request_snapshot" | "client_ping" | "custom";
type WebSocketConnectionStatus = "idle" | "connecting" | "connected" | "disconnected" | "error";

const connectionStatusLabels: Record<WebSocketConnectionStatus, string> = {
  idle: "待连接",
  connecting: "连接中",
  connected: "已连接",
  disconnected: "已断开",
  error: "连接异常",
};

interface OpenSocketOptions {
  announceSuccess?: boolean;
  openEventType?: string;
  openMessage?: string;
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

function buildOutboundMessage(messageType: OutboundMessageType) {
  const requestId = `${messageType}-${Date.now()}`;
  switch (messageType) {
    case "subscribe_device_status":
      return formatJson({ type: "subscribe_device_status", request_id: requestId });
    case "request_snapshot":
      return formatJson({ type: "request_snapshot", request_id: requestId });
    case "client_ping":
      return formatJson({ type: "client_ping", request_id: requestId });
    default:
      return formatJson({ type: "client_ping", request_id: requestId, payload: { note: "可在这里改成自定义 JSON 消息" } });
  }
}

// 合同第18条：WebSocket 接口页必须升级为可连接、可监听、可重连的在线监听台。
export function ApiWebSocketPage() {
  const { message } = App.useApp();
  const accessToken = useAuthStore((state) => state.accessToken);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const socketRef = useRef<WebSocket | null>(null);
  const accessTokenRef = useRef(accessToken);
  const sessionRef = useRef<APIWebSocketDebugSession | null>(null);
  const shouldRemainConnectedRef = useRef(false);
  const reconnectAttemptRef = useRef(0);
  const reconnectTimerRef = useRef<number | null>(null);
  const openSocketRef = useRef<(nextSession: APIWebSocketDebugSession, options?: OpenSocketOptions) => void>(() => undefined);
  const previousAccessTokenRef = useRef(accessToken);

  const docQuery = useQuery({
    queryKey: ["api-platform", "websocket"],
    queryFn: getAPIWebSocketDocument,
    enabled: platformReachable,
  });

  const documentUnavailable = !platformReachable || docQuery.isError;
  const document = documentUnavailable ? undefined : docQuery.data;
  const [selectedEntryId, setSelectedEntryId] = useState("");
  const [session, setSession] = useState<APIWebSocketDebugSession | null>(null);
  const [connectionStatus, setConnectionStatus] = useState<WebSocketConnectionStatus>("idle");
  const [logs, setLogs] = useState<WebSocketLogItem[]>([]);
  const [rawPayload, setRawPayload] = useState("{}");
  const [isSessionSubmitting, setIsSessionSubmitting] = useState(false);
  const [outboundMessageType, setOutboundMessageType] = useState<OutboundMessageType>("client_ping");
  const [outboundText, setOutboundText] = useState(buildOutboundMessage("client_ping"));

  const channels = useMemo(() => document?.channels ?? [], [document?.channels]);
  const selectedChannel = useMemo(() => {
    return channels.find((item) => item.entry.id === selectedEntryId) ?? channels[0] ?? null;
  }, [channels, selectedEntryId]);

  useEffect(() => {
    if (!selectedEntryId && channels.length) {
      setSelectedEntryId(channels[0].entry.id);
    }
  }, [channels, selectedEntryId]);

  accessTokenRef.current = accessToken;
  sessionRef.current = session;

  const appendLog = useCallback((payload: Omit<WebSocketLogItem, "id">) => {
    setLogs((currentValue) => [
      {
        id: `${Date.now()}-${Math.random().toString(16).slice(2)}`,
        ...payload,
      },
      ...currentValue,
    ].slice(0, 20));
  }, []);

  const closeSocket = useCallback(() => {
    if (reconnectTimerRef.current !== null) {
      window.clearTimeout(reconnectTimerRef.current);
      reconnectTimerRef.current = null;
    }

    const socket = socketRef.current;
    socketRef.current = null;
    if (socket) {
      socket.onopen = null;
      socket.onmessage = null;
      socket.onerror = null;
      socket.onclose = null;
      socket.close();
    }
  }, []);

  const openSocket = useCallback((nextSession: APIWebSocketDebugSession, options: OpenSocketOptions = {}) => {
    const token = accessTokenRef.current;
    if (!token) {
      shouldRemainConnectedRef.current = false;
      setConnectionStatus("error");
      appendLog({
        direction: "系统",
        eventType: "system.auth-missing",
        timestamp: new Date().toLocaleString(),
        payloadText: formatJson({ message: "当前登录态不可用，WebSocket 监听已停止。" }),
        status: "error",
      });
      return;
    }

    closeSocket();
    const socket = new WebSocket(buildSocketURL(nextSession.connection_url, token));
    socketRef.current = socket;

    socket.onopen = () => {
      if (socketRef.current !== socket) {
        return;
      }
      reconnectAttemptRef.current = 0;
      setConnectionStatus("connected");
      appendLog({
        direction: "系统",
        eventType: options.openEventType ?? "system.open",
        timestamp: new Date().toLocaleString(),
        payloadText: formatJson({
          message: options.openMessage ?? nextSession.message,
          connection_url: nextSession.connection_url,
        }),
        status: "success",
      });
      if (options.announceSuccess !== false) {
        message.success("WebSocket 监听连接成功");
      }
    };

    socket.onmessage = (event) => {
      if (socketRef.current !== socket) {
        return;
      }
      setRawPayload(event.data);
      try {
        const parsedData = JSON.parse(event.data);
        appendLog({
          direction: "下行",
          eventType: parsedData.eventType ?? parsedData.type ?? "unknown",
          timestamp: parsedData.timestamp ?? new Date().toLocaleString(),
          payloadText: formatJson(parsedData),
          status: "info",
        });
      } catch {
        appendLog({
          direction: "下行",
          eventType: "raw.message",
          timestamp: new Date().toLocaleString(),
          payloadText: String(event.data),
          status: "warning",
        });
      }
    };

    socket.onerror = () => {
      if (socketRef.current !== socket) {
        return;
      }
      setConnectionStatus("error");
      appendLog({
        direction: "系统",
        eventType: "system.error",
        timestamp: new Date().toLocaleString(),
        payloadText: formatJson({ message: "WebSocket 连接发生异常，系统将尝试自动恢复。" }),
        status: "error",
      });
    };

    socket.onclose = () => {
      if (socketRef.current !== socket) {
        return;
      }
      socketRef.current = null;
      setConnectionStatus("disconnected");
      appendLog({
        direction: "系统",
        eventType: "system.close",
        timestamp: new Date().toLocaleString(),
        payloadText: formatJson({ message: shouldRemainConnectedRef.current ? "WebSocket 连接已关闭，正在自动重连。" : "WebSocket 连接已关闭。" }),
        status: "warning",
      });

      if (!shouldRemainConnectedRef.current || !sessionRef.current || !accessTokenRef.current) {
        return;
      }
      const reconnectDelay = Math.min(1_000 * 2 ** reconnectAttemptRef.current, 30_000);
      reconnectAttemptRef.current += 1;
      reconnectTimerRef.current = window.setTimeout(() => {
        reconnectTimerRef.current = null;
        if (!shouldRemainConnectedRef.current || !sessionRef.current) {
          return;
        }
        setConnectionStatus("connecting");
        openSocketRef.current(sessionRef.current, {
          announceSuccess: false,
          openEventType: "system.reconnected",
          openMessage: "WebSocket 监听连接已自动恢复。",
        });
      }, reconnectDelay);
    };
  }, [appendLog, closeSocket, message]);
  openSocketRef.current = openSocket;

  useEffect(() => {
    const previousToken = previousAccessTokenRef.current;
    previousAccessTokenRef.current = accessToken;
    if (!previousToken || !accessToken || previousToken === accessToken) {
      return;
    }
    if (!shouldRemainConnectedRef.current || !sessionRef.current) {
      return;
    }

    setConnectionStatus("connecting");
    appendLog({
      direction: "系统",
      eventType: "system.auth-refreshed",
      timestamp: new Date().toLocaleString(),
      payloadText: formatJson({ message: "平台登录令牌已续期，正在重建 WebSocket 监听连接。" }),
      status: "info",
    });
    openSocketRef.current(sessionRef.current, {
      announceSuccess: false,
      openEventType: "system.reauthenticated",
      openMessage: "WebSocket 监听已使用新登录令牌恢复。",
    });
  }, [accessToken, appendLog]);

  useEffect(() => {
    return () => {
      shouldRemainConnectedRef.current = false;
      closeSocket();
    };
  }, [closeSocket]);

  useEffect(() => {
    if (!platformReachable && connectionStatus === "idle") {
      setConnectionStatus("disconnected");
    }
  }, [connectionStatus, platformReachable]);

  const connectWebSocket = async (channel: APIWebSocketChannel, announceSuccess = true) => {
    if (!channel) {
      return;
    }
    if (!accessTokenRef.current) {
      message.error("当前登录态不可用，无法建立 WebSocket 连接");
      return;
    }
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法建立 WebSocket 连接");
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
      sessionRef.current = nextSession;
      shouldRemainConnectedRef.current = true;
      openSocket(nextSession, { announceSuccess });
    } catch (error) {
      setConnectionStatus("error");
      message.error(error instanceof Error ? error.message : "创建 WebSocket 调试会话失败");
    } finally {
      setIsSessionSubmitting(false);
    }
  };

  const handleChannelSelect = (entryID: string) => {
    if (entryID === selectedEntryId) {
      return;
    }
    shouldRemainConnectedRef.current = false;
    closeSocket();
    setSession(null);
    setConnectionStatus("idle");
    setLogs([]);
    setRawPayload("{}");
    setSelectedEntryId(entryID);
  };

  const disconnectWebSocket = async () => {
    if (!selectedChannel) {
      return;
    }

    shouldRemainConnectedRef.current = false;
    closeSocket();
    setConnectionStatus("disconnected");
    setSession(null);
    if (!platformReachable) {
      message.success("已在本地停止 WebSocket 重连");
      return;
    }

    setIsSessionSubmitting(true);
    try {
      await openAPIWebSocketSession({
        entry_id: selectedChannel.entry.id,
        action: "disconnect",
      });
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
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法重连 WebSocket");
      return;
    }

    closeSocket();
    shouldRemainConnectedRef.current = true;
    setLogs([]);
    setRawPayload("{}");
    await connectWebSocket(selectedChannel, true);
  };

  const handleMessageTypeChange = (nextType: OutboundMessageType) => {
    setOutboundMessageType(nextType);
    setOutboundText(buildOutboundMessage(nextType));
  };

  const sendBidirectionalMessage = () => {
    const socket = socketRef.current;
    if (!socket || socket.readyState !== WebSocket.OPEN) {
      message.warning("请先建立 WebSocket 连接后再发送双向消息");
      return;
    }

    let parsedMessage: Record<string, unknown>;
    try {
      parsedMessage = JSON.parse(outboundText) as Record<string, unknown>;
    } catch {
      message.warning("双向消息必须是合法 JSON");
      return;
    }

    socket.send(outboundText);
    appendLog({
      direction: "上行",
      eventType: typeof parsedMessage.type === "string" ? parsedMessage.type : "client.message",
      timestamp: new Date().toLocaleString(),
      payloadText: formatJson(parsedMessage),
      status: "success",
    });
    setRawPayload(formatJson(parsedMessage));
    message.success("双向消息已发送");
  };

  return (
    <Space className="api-platform-page" direction="vertical" size={16} style={{ width: "100%" }}>
      {docQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="WebSocket 通道加载失败"
          description={getRequestErrorDescription(docQuery.error, "当前无法读取 WebSocket 通道和事件定义。")}
          action={<Button onClick={() => void docQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <div className="table-summary">
        <StatisticCard statistic={{ title: "通道数量", value: document ? channels.length : "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "监听事件", value: logs.length, suffix: "条" }} />
        <StatisticCard statistic={{ title: "连接状态", value: connectionStatusLabels[connectionStatus], description: session?.heartbeat ?? document?.heartbeat ?? "-" }} />
        <StatisticCard statistic={{ title: "通信模式", value: "双向", description: document?.protocol ?? "-" }} />
        <StatisticCard statistic={{ title: "鉴权方式", value: "登录态继承", description: document?.auth_mode ?? "-" }} />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="32%" title="通道目录">
          <List
            rowKey={(item) => item.entry.id}
            locale={{ emptyText: documentUnavailable ? "平台服务暂不可达，正在等待自动恢复" : docQuery.isLoading ? "通道目录加载中" : "暂无可监听通道" }}
            dataSource={channels}
            renderItem={(item) => (
              <List.Item
                className={`debugger-preset debugger-preset--compact ${item.entry.id === selectedEntryId ? "debugger-preset--active" : ""}`}
                onClick={() => handleChannelSelect(item.entry.id)}
              >
                <div className="debugger-preset__compact-row">
                  <Tag color="blue" bordered={false} className="debugger-method-tag">WS</Tag>
                  <Typography.Text strong className="debugger-preset__compact-title" ellipsis={{ tooltip: item.entry.name_zh }}>
                    {item.entry.name_zh}
                  </Typography.Text>
                  <Typography.Text className="debugger-preset__compact-path" ellipsis={{ tooltip: item.entry.channel }}>
                    {item.entry.channel}
                  </Typography.Text>
                  <Space size={2} className="debugger-preset__compact-icons">
                    <Button
                      type="text"
                      size="small"
                      icon={<LinkOutlined />}
                      onClick={(event) => {
                        event.stopPropagation();
                        void copyTextToClipboard(item.entry.channel).then((copied) => {
                          if (copied) {
                            message.success("通道地址已复制");
                          } else {
                            message.error("通道地址复制失败，请手动选择内容");
                          }
                        });
                      }}
                    />
                  </Space>
                </div>
              </List.Item>
            )}
          />
        </ProCard>

        <ProCard
          colSpan="68%"
          title="监听控制区"
          extra={
            <Space size={8} wrap>
              <Tag color={connectionStatus === "connected" ? "success" : connectionStatus === "error" ? "error" : "default"}>
                {connectionStatusLabels[connectionStatus]}
              </Tag>
              <Button
                type="primary"
                icon={<PlayCircleOutlined />}
                loading={isSessionSubmitting}
                disabled={documentUnavailable || !selectedChannel || connectionStatus === "connecting" || isSessionSubmitting}
                onClick={() => selectedChannel && void connectWebSocket(selectedChannel)}
              >
                连接
              </Button>
              <Button
                icon={<PauseCircleOutlined />}
                loading={isSessionSubmitting}
                disabled={connectionStatus !== "connected" && connectionStatus !== "error" && !shouldRemainConnectedRef.current}
                onClick={() => void disconnectWebSocket()}
              >
                断开
              </Button>
              <Button icon={<RedoOutlined />} disabled={documentUnavailable || !selectedChannel || isSessionSubmitting} onClick={() => void handleReconnect()}>
                重连
              </Button>
            </Space>
          }
        >
          {selectedChannel ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Descriptions
                column={1}
                items={[
                  { key: "name", label: "通道名称", children: selectedChannel.entry.name_zh },
                  { key: "url", label: "连接地址", children: <HorizontalText value={selectedChannel.connection_url} copyable maxWidth="100%" /> },
                  { key: "heartbeat", label: "保活说明", children: selectedChannel.heartbeat },
                  { key: "structure", label: "事件结构", children: selectedChannel.event_structure.join(" / ") },
                ]}
              />
              <ProCard title="接入说明">
                <ol className="api-platform-step-list">
                  {(document?.usage_steps ?? []).map((step) => (
                    <li key={step}>{step}</li>
                  ))}
                </ol>
              </ProCard>
              <CodePreview title="双向连接示例" code={selectedChannel.connection_example} language="javascript" theme="light" />
              <ProCard
                title="双向消息发送区"
                extra={
                  <Tag color={connectionStatus === "connected" ? "success" : "default"}>
                    {connectionStatus === "connected" ? "可发送" : "待连接"}
                  </Tag>
                }
              >
                <Space direction="vertical" size={12} style={{ width: "100%" }}>
                  <Space size={12} wrap>
                    <Select<OutboundMessageType>
                      value={outboundMessageType}
                      style={{ width: 180 }}
                      options={[
                        { label: "订阅设备状态", value: "subscribe_device_status" },
                        { label: "主动请求快照", value: "request_snapshot" },
                        { label: "客户端 Ping", value: "client_ping" },
                        { label: "自定义 JSON", value: "custom" },
                      ]}
                      onChange={handleMessageTypeChange}
                    />
                    <Button
                      type="primary"
                      icon={<SendOutlined />}
                      disabled={connectionStatus !== "connected"}
                      onClick={sendBidirectionalMessage}
                    >
                      发送双向消息
                    </Button>
                  </Space>
                  <Input.TextArea
                    value={outboundText}
                    rows={6}
                    onChange={(event) => {
                      setOutboundMessageType("custom");
                      setOutboundText(event.target.value);
                    }}
                  />
                </Space>
              </ProCard>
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
                      {
                        title: "方向",
                        dataIndex: "direction",
                        width: 110,
                        render: (_, record) => (
                          <Tag color={record.direction === "上行" ? "processing" : record.direction === "下行" ? "success" : "default"}>
                            {record.direction}
                          </Tag>
                        ),
                      },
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
                  <CodePreview title="原始 JSON" code={rawPayload} language="json" minHeight={220} maxHeight={560} theme="light" />
                </Space>
              </ProCard>
            </Space>
          ) : (
            <Empty description={documentUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "请先选择一个通道"} />
          )}
        </ProCard>
      </ProCard>
    </Space>
  );
}
