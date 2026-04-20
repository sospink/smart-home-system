import { BookOutlined } from "@ant-design/icons";
import { ProCard, ProTable, StatisticCard } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Empty, Input, Space, Tag, Typography } from "antd";
import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { getAPIPlatformDocumentation } from "../../services/api-platform";
import type { APIErrorCode, APIRegistryEntry } from "../../types/api";

// 合同第20条：完整 API 文档页必须统一汇总文档章节、错误码、注册中心状态和快速调试入口。
export function ApiDocsPage() {
  const navigate = useNavigate();
  const [keyword, setKeyword] = useState("");
  const [activeSectionKey, setActiveSectionKey] = useState("quick-start");
  const docsQuery = useQuery({
    queryKey: ["api-platform", "docs"],
    queryFn: getAPIPlatformDocumentation,
  });

  const documentation = docsQuery.data;
  const sections = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase();
    return (documentation?.sections ?? []).filter((section) => {
      if (!normalizedKeyword) {
        return true;
      }

      return [section.title, section.summary, section.bullets.join(" ")]
        .join(" ")
        .toLowerCase()
        .includes(normalizedKeyword);
    });
  }, [documentation?.sections, keyword]);

  const activeSection = sections.find((section) => section.key === activeSectionKey) ?? sections[0] ?? null;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "文档章节", value: documentation?.sections.length ?? 0, suffix: "节" }} />
        <StatisticCard statistic={{ title: "错误码", value: documentation?.error_codes.length ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "注册中心能力", value: documentation?.registry.length ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "快速入口", value: documentation?.quick_actions.length ?? 0, suffix: "个" }} />
      </div>

      {docsQuery.isError ? (
        <Alert showIcon type="error" message="API 文档加载失败" description="当前无法获取完整 API 文档，请稍后刷新重试。" />
      ) : null}

      <ProCard split="vertical" gutter={16} title="API 文档使用入口">
        <ProCard colSpan="33.3%" title="文档目录检索">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              左侧目录支持按关键字筛选章节并切换正文，直接体现完整 API 文档的目录化阅读能力、分类检索能力和章节跳转能力。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="blue">交互入口：目录搜索框 + 章节按钮</Tag>
              <Tag>建议操作：搜索认证 / MQTT / WebSocket 等关键词</Tag>
            </Space>
            <Button icon={<BookOutlined />} onClick={() => setActiveSectionKey(sections[0]?.key ?? "quick-start")}>
              回到首个文档章节
            </Button>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="注册中心状态总览">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              中下部注册中心表格直接展示 REST / WebSocket / MQTT 能力与状态标签，页面内即可区分当前可调试、需 Broker、需硬件和预留扩展项。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="success">当前可调试</Tag>
              <Tag color="orange">需Broker</Tag>
              <Tag color="volcano">需硬件</Tag>
              <Tag>预留扩展</Tag>
            </Space>
            <Typography.Text type="secondary">可直接滚动查看注册中心表格，不依赖额外说明文档。</Typography.Text>
          </Space>
        </ProCard>
        <ProCard colSpan="33.3%" title="错误码与快速联调">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Typography.Text type="secondary">
              页面下方同时提供错误码说明与快速调试入口，形成“查看文档 → 查看状态 → 进入联调”的闭环。
            </Typography.Text>
            <Space size={[8, 8]} wrap>
              <Tag color="gold">错误码说明</Tag>
              <Tag color="processing">快速调试入口</Tag>
            </Space>
            <Button type="primary" onClick={() => navigate(documentation?.quick_actions?.[0] ?? "/admin/api/debugger")}>
              立即进入联调入口
            </Button>
          </Space>
        </ProCard>
      </ProCard>

      <ProCard split="vertical">
        <ProCard title="文档目录" colSpan="30%">
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Input value={keyword} onChange={(event) => setKeyword(event.target.value)} placeholder="搜索章节标题 / 说明" />
            <div className="doc-section-list">
              {sections.map((section) => (
                <Button key={section.key} type={section.key === activeSection?.key ? "primary" : "default"} icon={<BookOutlined />} onClick={() => setActiveSectionKey(section.key)}>
                  {section.title}
                </Button>
              ))}
            </div>
          </Space>
        </ProCard>
        <ProCard title={activeSection?.title ?? "文档正文"} colSpan="70%">
          {activeSection ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Typography.Paragraph type="secondary">{activeSection.summary}</Typography.Paragraph>
              <ul className="api-platform-bullet-list">
                {activeSection.bullets.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
              <CodePreview title="代码示例" code={activeSection.code_example} />
            </Space>
          ) : (
            <Empty description="当前筛选条件下暂无匹配章节。" />
          )}
        </ProCard>
      </ProCard>

      <ProTable<APIRegistryEntry>
        rowKey="id"
        search={false}
        options={false}
        headerTitle="注册中心状态总览"
        dataSource={documentation?.registry ?? []}
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        locale={{ emptyText: docsQuery.isLoading ? "注册中心加载中" : "当前暂无注册能力" }}
        columns={[
          { title: "能力名称", dataIndex: "name_zh", width: 220, render: (_, record) => <HorizontalText value={record.name_zh} strong maxWidth={180} /> },
          { title: "协议", dataIndex: "protocol", width: 120, render: (_, record) => <Tag>{record.protocol}</Tag> },
          { title: "分组", dataIndex: "group", width: 160, render: (_, record) => <Tag>{record.group}</Tag> },
          {
            title: "路径 / 通道 / Topic",
            width: 320,
            render: (_, record) => <HorizontalText value={record.path || record.channel || record.topic} maxWidth={280} copyable />,
          },
          {
            title: "状态",
            width: 200,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                <Tag color={record.status === "available" ? "success" : "default"}>{record.status === "available" ? "当前可调试" : "预留扩展"}</Tag>
                {record.requires_broker ? <Tag color="orange">需Broker</Tag> : null}
                {record.requires_hardware ? <Tag color="volcano">需硬件</Tag> : null}
              </Space>
            ),
          },
          { title: "能力标签", width: 220, render: (_, record) => record.tags.join(" / ") },
        ]}
      />

      <ProTable<APIErrorCode>
        rowKey="code"
        search={false}
        options={false}
        headerTitle="错误码说明"
        dataSource={documentation?.error_codes ?? []}
        pagination={false}
        locale={{ emptyText: docsQuery.isLoading ? "错误码加载中" : "当前暂无错误码说明" }}
        columns={[
          { title: "状态码", dataIndex: "code", width: 120 },
          { title: "含义", dataIndex: "meaning", width: 200 },
          { title: "处理建议", dataIndex: "handling_tip" },
        ]}
      />

      <ProCard title="快速调试入口">
        {(documentation?.quick_actions ?? []).length ? (
          <div className="api-platform-action-grid">
            {(documentation?.quick_actions ?? []).map((path) => (
              <Button key={path} onClick={() => navigate(path)}>
                {path}
              </Button>
            ))}
          </div>
        ) : (
          <Empty description="当前没有可用的快速调试入口" />
        )}
      </ProCard>
    </Space>
  );
}
