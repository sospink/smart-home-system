import {
  CopyOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Descriptions, Empty, Input, List, Modal, Space, Table, Tag, Typography } from "antd";
import { useState, useSyncExternalStore } from "react";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { copyTextToClipboard } from "../../lib/clipboard";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { executeAPIMQTTSession, getAPIMQTTDocument } from "../../services/api-platform";
import type { APIMQTTTopic } from "../../types/api";

// 合同第19条：MQTT 接口页展示 Topic、订阅发布方式和报文结构，真实执行必须等待 Broker 接入。
export function ApiMQTTPage() {
  const { message } = App.useApp();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const docQuery = useQuery({
    queryKey: ["api-platform", "mqtt"],
    queryFn: getAPIMQTTDocument,
    enabled: platformReachable,
  });

  const documentUnavailable = !platformReachable || docQuery.isError;
  const document = documentUnavailable ? undefined : docQuery.data;
  const topics = document?.topics ?? [];
  const [selectedEntryId, setSelectedEntryId] = useState("");
  const [payloadDrafts, setPayloadDrafts] = useState<Record<string, string>>({});
  const [sessionResult, setSessionResult] = useState<Awaited<ReturnType<typeof executeAPIMQTTSession>> | null>(null);
  const selectedTopic = topics.find((item) => item.id === selectedEntryId) ?? topics[0] ?? null;
  const effectiveSelectedEntryId = selectedTopic?.id ?? "";
  const payloadText = selectedTopic
    ? payloadDrafts[selectedTopic.id] ?? selectedTopic.payload_example ?? ""
    : "";
  const sessionMutation = useMutation({
    mutationFn: (action: "test" | "publish" | "subscribe") => executeAPIMQTTSession({
      entry_id: selectedTopic?.id ?? "",
      action,
      payload: payloadText,
    }),
    onSuccess: (result) => {
      setSessionResult(result);
      message.success(result.message);
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "MQTT 调试动作执行失败")),
  });

  const visibleSessionResult = documentUnavailable ? null : sessionResult;

  const executeAction = (action: "test" | "publish" | "subscribe") => {
    if (!selectedTopic || documentUnavailable || !document?.execution_available) {
      message.warning("平台服务或 MQTT Broker 暂不可用，当前无法执行联调");
      return;
    }
    if (action === "publish") {
      Modal.confirm({
        title: "确认发布 MQTT 消息",
        content: "消息将发送到真实 Broker；若现场执行器已订阅该 Topic，可能立即触发设备或场景动作。",
        okText: "确认发布",
        cancelText: "取消",
        onOk: () => sessionMutation.mutate(action),
      });
      return;
    }
    sessionMutation.mutate(action);
  };

  const renderStatusTag = (topic: APIMQTTTopic) => {
    return (
      <Space size={4} wrap>
        <Tag color={topic.status === "available" ? "success" : "default"}>
          {topic.status === "available" ? "可执行" : "待接入"}
        </Tag>
        {topic.requires_broker ? <Tag color="orange">需 Broker</Tag> : null}
        {topic.requires_hardware ? <Tag color="volcano">需硬件</Tag> : null}
      </Space>
    );
  };

  return (
    <Space className="api-platform-page" direction="vertical" size={16} style={{ width: "100%" }}>
      {docQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="MQTT 接口文档加载失败"
          description={getRequestErrorDescription(docQuery.error, "当前无法读取 MQTT Topic 和接入定义。")}
          action={<Button onClick={() => void docQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <div className="table-summary">
        <StatisticCard statistic={{ title: "Topic数量", value: document ? topics.length : "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "执行状态", value: document?.execution_status ?? "-" }} />
        <StatisticCard statistic={{ title: "Broker地址", value: document?.broker_url || "-" }} />
        <StatisticCard statistic={{ title: "当前方向", value: selectedTopic?.direction ?? "-", description: selectedTopic?.qos ? `QoS ${selectedTopic.qos}` : "-" }} />
      </div>

      {!docQuery.isError ? (
        <Alert
          showIcon
          type={document?.execution_available ? "success" : "warning"}
          message={document?.execution_status ?? "正在检查 MQTT 执行能力"}
          description={document?.status_note ?? "正在读取 MQTT Broker 配置状态。"}
        />
      ) : null}

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="32%" title="Topic目录">
          <List
            rowKey="id"
            locale={{ emptyText: documentUnavailable ? "平台服务暂不可达，正在等待自动恢复" : docQuery.isLoading ? "Topic 目录加载中" : "暂无可用 Topic" }}
            dataSource={topics}
            renderItem={(item) => (
              <List.Item
                className={`debugger-preset debugger-preset--compact ${item.id === effectiveSelectedEntryId ? "debugger-preset--active" : ""}`}
                onClick={() => {
                  setSelectedEntryId(item.id);
                  setSessionResult(null);
                }}
              >
                <div className="debugger-preset__compact-row api-mqtt-topic-row">
                  <Tag color={item.direction === "publish" ? "green" : "blue"} bordered={false} className="debugger-method-tag">
                    {item.direction}
                  </Tag>
                  <Typography.Text strong className="debugger-preset__compact-title" ellipsis={{ tooltip: item.description }}>
                    {item.description}
                  </Typography.Text>
                  <Typography.Text className="debugger-preset__compact-path" ellipsis={{ tooltip: item.topic }}>
                    {item.topic}
                  </Typography.Text>
                  <Space size={2} className="debugger-preset__compact-icons">
                    <Button
                      type="text"
                      size="small"
                      icon={<CopyOutlined />}
                      onClick={(event) => {
                        event.stopPropagation();
                        void copyTextToClipboard(item.topic).then((copied) => {
                          if (copied) {
                            message.success("Topic 已复制");
                          } else {
                            message.error("Topic 复制失败，请手动选择内容");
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
          title="Topic 接入详情"
        >
          {selectedTopic ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Descriptions
                column={1}
                items={[
                  { key: "topic", label: "Topic 模板", children: <HorizontalText value={selectedTopic.topic} maxWidth="100%" copyable /> },
                  { key: "direction", label: "方向", children: selectedTopic.direction },
                  { key: "qos", label: "QoS", children: selectedTopic.qos },
                  { key: "condition", label: "执行条件", children: renderStatusTag(selectedTopic) },
                  { key: "client", label: "客户端标识", children: <HorizontalText value={document?.client_pattern} copyable /> },
                ]}
              />
              <ProCard title="接入步骤">
                <ol className="api-platform-step-list">
                  {(document?.usage_steps ?? []).map((step) => (
                    <li key={step}>{step}</li>
                  ))}
                </ol>
              </ProCard>
              <ProCard title="报文结构与模板">
                <Input.TextArea
                  rows={12}
                  value={payloadText}
                  onChange={(event) => {
                    setPayloadDrafts((current) => ({
                      ...current,
                      [selectedTopic.id]: event.target.value,
                    }));
                  }}
                  placeholder="请输入用于真实 Broker 联调的 JSON 报文"
                />
              </ProCard>
              <Space>
                <Button
                  type="primary"
                  loading={sessionMutation.isPending && sessionMutation.variables === "test"}
                  disabled={documentUnavailable || !document?.execution_available || sessionMutation.isPending}
                  onClick={() => executeAction("test")}
                >
                  连接测试
                </Button>
                <Button
                  loading={sessionMutation.isPending && sessionMutation.variables === "publish"}
                  disabled={documentUnavailable || !document?.execution_available || selectedTopic.direction !== "publish" || sessionMutation.isPending}
                  onClick={() => executeAction("publish")}
                >
                  发布消息
                </Button>
                <Button
                  loading={sessionMutation.isPending && sessionMutation.variables === "subscribe"}
                  disabled={documentUnavailable || !document?.execution_available || selectedTopic.direction !== "subscribe" || sessionMutation.isPending}
                  onClick={() => executeAction("subscribe")}
                >
                  限时订阅
                </Button>
                <Button
                  icon={<CopyOutlined />}
                  onClick={() => {
                    void copyTextToClipboard(payloadText).then((copied) => {
                      if (copied) {
                        message.success("报文示例已复制");
                      } else {
                        message.error("报文复制失败，请手动选择内容");
                      }
                    });
                  }}
                >
                  复制报文
                </Button>
                <Button
                  onClick={() => {
                    setPayloadDrafts((current) => ({
                      ...current,
                      [selectedTopic.id]: selectedTopic.payload_example ?? "",
                    }));
                    message.success("已恢复 Topic 示例报文");
                  }}
                >
                  恢复示例
                </Button>
              </Space>
              {visibleSessionResult ? (
                <div>
                  <Typography.Title level={5}>最近执行结果</Typography.Title>
                  <Alert showIcon type="success" message={visibleSessionResult.message} description={visibleSessionResult.status_note} />
                  <Table
                    rowKey={(record) => `${record.timestamp}-${record.direction}-${record.topic}`}
                    size="small"
                    pagination={false}
                    scroll={{ x: "max-content" }}
                    dataSource={visibleSessionResult.logs}
                    columns={[
                      { title: "时间", dataIndex: "timestamp", width: 190 },
                      { title: "方向", dataIndex: "direction", width: 90 },
                      { title: "Topic", dataIndex: "topic", width: 320, ellipsis: true },
                      { title: "消息", dataIndex: "message", width: 360, ellipsis: true },
                      { title: "状态", dataIndex: "status", width: 90, render: (value) => <Tag color="success">{value}</Tag> },
                    ]}
                  />
                </div>
              ) : null}
              <Space direction="vertical" size={16} style={{ width: "100%" }}>
                <CodePreview title="订阅命令" code={document?.subscribe_code ?? "-"} language="shell" minHeight={160} maxHeight={260} theme="light" />
                <CodePreview title="发布命令" code={document?.publish_code ?? "-"} language="shell" minHeight={160} maxHeight={260} theme="light" />
              </Space>
            </Space>
          ) : (
            <Empty description={documentUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "请先选择一个 Topic"} />
          )}
        </ProCard>
      </ProCard>
    </Space>
  );
}
