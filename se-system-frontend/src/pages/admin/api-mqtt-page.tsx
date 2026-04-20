import {
  CopyOutlined,
  PlayCircleOutlined,
  SendOutlined,
  SyncOutlined,
} from "@ant-design/icons";
import { ProCard, ProDescriptions, ProTable, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { App, Button, Empty, Input, List, Space, Tag, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { executeAPIMQTTSession, getAPIMQTTDocument } from "../../services/api-platform";
import type { APIMQTTDebugSession, APIMQTTTopic } from "../../types/api";

// 合同第19条：MQTT 接口页必须升级为平台内调试台，并明确后续真实 Broker 扩展边界。
export function ApiMQTTPage() {
  const { message } = App.useApp();
  const docQuery = useQuery({
    queryKey: ["api-platform", "mqtt"],
    queryFn: getAPIMQTTDocument,
  });

  const document = docQuery.data;
  const topics = document?.topics ?? [];
  const [selectedEntryId, setSelectedEntryId] = useState("");
  const [payloadText, setPayloadText] = useState("");
  const [sessionResult, setSessionResult] = useState<APIMQTTDebugSession | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const selectedTopic = useMemo(() => {
    return topics.find((item) => item.id === selectedEntryId) ?? topics[0] ?? null;
  }, [selectedEntryId, topics]);

  useEffect(() => {
    if (!selectedEntryId && topics.length) {
      setSelectedEntryId(topics[0].id);
    }
  }, [selectedEntryId, topics]);

  useEffect(() => {
    if (!selectedTopic) {
      return;
    }

    setPayloadText(selectedTopic.payload_example ?? "");
    setSessionResult(null);
  }, [selectedTopic?.id]);

  const handleExecuteAction = async (action: "test" | "publish" | "subscribe") => {
    if (!selectedTopic) {
      message.warning("请先选择需要调试的 Topic");
      return;
    }

    setIsSubmitting(true);
    try {
      const result = await executeAPIMQTTSession({
        entry_id: selectedTopic.id,
        action,
        payload: payloadText,
      });
      setSessionResult(result);
      message.success(result.message);
    } catch (error) {
      message.error(error instanceof Error ? error.message : "MQTT 调试动作执行失败");
    } finally {
      setIsSubmitting(false);
    }
  };

  const renderStatusTag = (topic: APIMQTTTopic) => {
    if (topic.status === "planned") {
      return <Tag color="default">预留扩展</Tag>;
    }

    if (topic.requires_broker) {
      return <Tag color="orange">需Broker</Tag>;
    }

    if (topic.requires_hardware) {
      return <Tag color="volcano">需硬件</Tag>;
    }

    return <Tag color="success">当前可调试</Tag>;
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "Topic数量", value: topics.length, suffix: "个" }} />
        <StatisticCard statistic={{ title: "平台内日志", value: sessionResult?.logs.length ?? 0, suffix: "条" }} />
        <StatisticCard statistic={{ title: "Broker Profile", value: sessionResult?.broker_profile ?? "platform-debug", description: document?.broker_url ?? "-" }} />
        <StatisticCard statistic={{ title: "当前定位", value: "平台内调试台", description: document?.status_note ?? "-" }} />
      </div>

      <ProCard split="vertical" gutter={16} title="MQTT 调试交互说明">
        <ProCard colSpan="33.3%" title="设备事件订阅">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              先在左侧选择 Topic，再点击“订阅日志”，即可在下方日志表格查看平台内事件流、订阅结果和状态回显，对应 MQTT 订阅能力演示。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="blue">订阅动作：subscribe</Tag>
              <Tag>交互入口：左侧 Topic 目录 + 订阅日志按钮</Tag>
            </Space>
            <Typography.Text type="secondary">推荐联调 Topic：设备状态上报 / 告警事件。</Typography.Text>
            <Button disabled={!selectedTopic} icon={<SyncOutlined />} onClick={() => void handleExecuteAction("subscribe")}>
              立即演示订阅日志
            </Button>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="设备控制发布">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              在右侧编辑报文后点击“发布模拟”，即可演示控制 Topic 的指令下发、平台内发布结果和执行日志，对应 MQTT 发布能力。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="green">发布动作：publish</Tag>
              <Tag>交互入口：报文编辑区 + 发布模拟按钮</Tag>
            </Space>
            <Typography.Text type="secondary">推荐联调 Topic：device-control-topic。</Typography.Text>
            <Button type="primary" disabled={!selectedTopic} icon={<SendOutlined />} onClick={() => void handleExecuteAction("publish")}>
              立即演示发布模拟
            </Button>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="连通性与扩展边界">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              点击“连接测试”可快速验证当前 Topic 是否可进入平台内调试链路；页面同时通过状态标签清晰区分当前可调试、需 Broker、需硬件和预留扩展项。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="purple">连接测试：test</Tag>
              <Tag>状态识别：当前可调试 / 需Broker / 需硬件 / 预留扩展</Tag>
            </Space>
            <Typography.Text type="secondary">后续接入真实 Broker 时，仅替换执行器，不重做页面结构。</Typography.Text>
            <Button disabled={!selectedTopic} icon={<PlayCircleOutlined />} onClick={() => void handleExecuteAction("test")}>
              立即演示连接测试
            </Button>
          </Space>
        </ProCard>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="28%" title="Topic目录">
          <List
            rowKey="id"
            locale={{ emptyText: docQuery.isLoading ? "Topic 目录加载中" : "暂无可用 Topic" }}
            dataSource={topics}
            renderItem={(item) => (
              <List.Item
                className={`debugger-preset ${item.id === selectedEntryId ? "debugger-preset--active" : ""}`}
                onClick={() => setSelectedEntryId(item.id)}
              >
                <Space direction="vertical" size={10} style={{ width: "100%" }}>
                  <Typography.Text strong>{item.topic}</Typography.Text>
                  <div className="debugger-preset__path-row">
                    <Typography.Text code className="debugger-preset__path-text">
                      {item.topic}
                    </Typography.Text>
                    <Button
                      type="text"
                      size="small"
                      icon={<CopyOutlined />}
                      onClick={(event) => {
                        event.stopPropagation();
                        navigator.clipboard.writeText(item.topic);
                        message.success("Topic 已复制");
                      }}
                    />
                  </div>
                  <Space size={[6, 6]} wrap className="debugger-preset__meta-row">
                    <Tag color={item.direction === "publish" ? "green" : "blue"}>{item.direction}</Tag>
                    {renderStatusTag(item)}
                  </Space>
                </Space>
              </List.Item>
            )}
          />
        </ProCard>

        <ProCard
          colSpan="72%"
          title="调试动作区"
          extra={
            <Space size={8} wrap>
              <Button icon={<PlayCircleOutlined />} loading={isSubmitting} onClick={() => void handleExecuteAction("test")}>
                连接测试
              </Button>
              <Button type="primary" icon={<SendOutlined />} loading={isSubmitting} onClick={() => void handleExecuteAction("publish")}>
                发布模拟
              </Button>
              <Button icon={<SyncOutlined />} loading={isSubmitting} onClick={() => void handleExecuteAction("subscribe")}>
                订阅日志
              </Button>
            </Space>
          }
        >
          {selectedTopic ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <ProDescriptions
                column={1}
                dataSource={selectedTopic}
                columns={[
                  { title: "Topic 模板", render: () => <HorizontalText value={selectedTopic.topic} maxWidth="100%" copyable /> },
                  { title: "方向", render: () => selectedTopic.direction },
                  { title: "QoS", render: () => selectedTopic.qos },
                  { title: "状态说明", render: () => renderStatusTag(selectedTopic) },
                ]}
              />
              <ProCard title="当前阶段说明">
                <Typography.Text type="secondary">{document?.status_note ?? "当前页面用于平台内 Topic 调试，后续真实 Broker 联调将复用同一页面结构。"}</Typography.Text>
              </ProCard>
              <ProCard title="报文结构与示例">
                <Input.TextArea
                  rows={12}
                  value={payloadText}
                  onChange={(event) => setPayloadText(event.target.value)}
                  placeholder="请输入需要发布或模拟订阅的 JSON 报文"
                />
              </ProCard>
              <Space>
                <Button
                  icon={<CopyOutlined />}
                  onClick={() => {
                    navigator.clipboard.writeText(payloadText);
                    message.success("报文示例已复制");
                  }}
                >
                  复制报文
                </Button>
                <Button
                  onClick={() => {
                    setPayloadText(selectedTopic.payload_example ?? "");
                    message.success("已恢复 Topic 示例报文");
                  }}
                >
                  恢复示例
                </Button>
              </Space>
              <ProCard title="订阅日志与执行反馈" extra={<Tag>{sessionResult?.action ?? "等待动作"}</Tag>}>
                <Space direction="vertical" size={16} style={{ width: "100%" }}>
                  <ProTable
                    rowKey={(record) => `${record.timestamp}-${record.direction}-${record.topic}`}
                    search={false}
                    options={false}
                    pagination={false}
                    dataSource={sessionResult?.logs ?? []}
                    locale={{ emptyText: "请先执行连接测试、发布模拟或订阅日志查看" }}
                    scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
                    columns={[
                      { title: "时间", dataIndex: "timestamp", width: 180 },
                      { title: "方向", dataIndex: "direction", width: 120, render: (_, record) => <Tag>{record.direction}</Tag> },
                      { title: "Topic", dataIndex: "topic", width: 280, render: (_, record) => <HorizontalText value={record.topic} maxWidth={240} copyable /> },
                      { title: "状态", dataIndex: "status", width: 120, render: (_, record) => <Tag>{record.status}</Tag> },
                      { title: "消息", dataIndex: "message", render: (_, record) => <HorizontalText value={record.message} maxWidth={320} /> },
                    ]}
                  />
                  <ProCard split="vertical">
                    <ProCard colSpan="50%">
                      <CodePreview title="订阅示例" code={document?.subscribe_code ?? "-"} language="shell" minHeight={180} maxHeight={280} />
                    </ProCard>
                    <ProCard colSpan="50%">
                      <CodePreview title="发布示例" code={document?.publish_code ?? "-"} language="shell" minHeight={180} maxHeight={280} />
                    </ProCard>
                  </ProCard>
                </Space>
              </ProCard>
            </Space>
          ) : (
            <Empty description="请先选择一个 Topic" />
          )}
        </ProCard>
      </ProCard>
    </Space>
  );
}
