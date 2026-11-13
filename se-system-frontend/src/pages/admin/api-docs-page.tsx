import { BookOutlined } from "@ant-design/icons";
import { ProCard, ProDescriptions, ProTable } from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Drawer, Empty, Input, Space, Tag, Typography } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import { useNavigate } from "react-router-dom";
import remarkGfm from "remark-gfm";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getAPIPlatformDocumentation } from "../../services/api-platform";
import type { APIErrorCode, APIParameterField, APIRegistryEntry } from "../../types/api";

type MarkdownLanguage = "json" | "javascript" | "typescript" | "python" | "html" | "css" | "markdown" | "shell" | "plaintext";

const markdownLanguageMap: Record<string, MarkdownLanguage> = {
  bash: "shell",
  css: "css",
  html: "html",
  javascript: "javascript",
  js: "javascript",
  json: "json",
  markdown: "markdown",
  md: "markdown",
  plaintext: "plaintext",
  py: "python",
  python: "python",
  shell: "shell",
  sh: "shell",
  ts: "typescript",
  tsx: "typescript",
  typescript: "typescript",
};

function resolveMarkdownLanguage(className?: string): MarkdownLanguage {
  const rawLanguage = /language-(\w+)/.exec(className ?? "")?.[1]?.toLowerCase();
  if (!rawLanguage) {
    return "plaintext";
  }

  return markdownLanguageMap[rawLanguage] ?? "plaintext";
}

const markdownComponents: Components = {
  h1: ({ children }) => <Typography.Title level={2}>{children}</Typography.Title>,
  h2: ({ children }) => <Typography.Title level={3}>{children}</Typography.Title>,
  h3: ({ children }) => <Typography.Title level={4}>{children}</Typography.Title>,
  p: ({ children }) => <Typography.Paragraph>{children}</Typography.Paragraph>,
  a: ({ children, href }) => (
    <Typography.Link href={href} target="_blank" rel="noreferrer">
      {children}
    </Typography.Link>
  ),
  code: ({ className, children }) => {
    if (!className?.startsWith("language-")) {
      return (
        <Typography.Text code>
          {children}
        </Typography.Text>
      );
    }

    const code = String(children).replace(/\n$/, "");
    return <CodePreview title="代码示例" code={code} language={resolveMarkdownLanguage(className)} minHeight={180} maxHeight={520} renderMode="static" />;
  },
  table: ({ children }) => (
    <div className="developer-markdown__table">
      <table>{children}</table>
    </div>
  ),
  blockquote: ({ children }) => <blockquote className="developer-markdown__quote">{children}</blockquote>,
};

function endpointTarget(record: APIRegistryEntry) {
  return record.path || record.channel || record.topic || "-";
}

function endpointAction(record: APIRegistryEntry) {
  if (record.protocol === "REST") {
    return record.method || "GET";
  }
  if (record.protocol === "WebSocket") {
    return "CONNECT / SEND";
  }
  return record.method || "publish / subscribe";
}

function parameterRows(record: APIRegistryEntry): APIParameterField[] {
  const schema = record.request_schema;
  return [
    ...(schema?.path_params ?? []),
    ...(schema?.query_params ?? []),
    ...(schema?.headers ?? []),
    ...(schema?.body_fields ?? []),
  ];
}

function endpointRequestExample(record: APIRegistryEntry) {
  if (record.sample_request?.trim()) {
    return record.sample_request;
  }
  if (record.protocol === "REST") {
    return `${record.method} ${record.path}`;
  }
  if (record.protocol === "WebSocket") {
    return JSON.stringify({ type: "client_ping", request_id: "ping-001" }, null, 2);
  }
  return JSON.stringify({ tenantCode: "<tenant_code>", command: "report_status" }, null, 2);
}

function endpointResponseExample(record: APIRegistryEntry) {
  if (record.sample_response?.trim()) {
    return record.sample_response;
  }
  return JSON.stringify({ message: "当前接口返回格式以实际响应体为准" }, null, 2);
}

function endpointErrorCodeExample(errorCodes: APIErrorCode[]) {
  return JSON.stringify(
    errorCodes.map((item) => ({
      status_code: item.code,
      meaning: item.meaning,
      handling_tip: item.handling_tip,
    })),
    null,
    2,
  );
}

// 合同第20条：完整 API 文档页必须统一汇总文档章节、错误码、注册中心状态和快速调试入口。
export function ApiDocsPage() {
  const navigate = useNavigate();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [keyword, setKeyword] = useState("");
  const [activeSectionKey, setActiveSectionKey] = useState("quick-start");
  const [selectedEntry, setSelectedEntry] = useState<APIRegistryEntry | null>(null);
  const docsQuery = useQuery({
    queryKey: ["api-platform", "docs"],
    queryFn: getAPIPlatformDocumentation,
    enabled: platformReachable,
  });

  const documentationUnavailable = !platformReachable || docsQuery.isError;
  const documentation = documentationUnavailable ? undefined : docsQuery.data;
  const sections = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase();
    return (documentation?.sections ?? []).filter((section) => {
      if (!normalizedKeyword) {
        return true;
      }

      return [section.title, section.summary, section.bullets.join(" "), section.content_markdown]
        .join(" ")
        .toLowerCase()
        .includes(normalizedKeyword);
    });
  }, [documentation?.sections, keyword]);

  const activeSection = sections.find((section) => section.key === activeSectionKey) ?? sections[0] ?? null;
  const registryItems = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLowerCase();
    return (documentation?.registry ?? []).filter((entry) => {
      if (!normalizedKeyword) {
        return true;
      }

      return [
        entry.name_zh,
        entry.description,
        entry.protocol,
        entry.method,
        entry.path,
        entry.channel,
        entry.topic,
        entry.group,
        entry.tags.join(" "),
        entry.contract_clauses.join(" "),
      ]
        .join(" ")
        .toLowerCase()
        .includes(normalizedKeyword);
    });
  }, [documentation?.registry, keyword]);

  const visibleSelectedEntry = documentationUnavailable ? null : selectedEntry;

  return (
    <Space className="api-platform-page" direction="vertical" size={16} style={{ width: "100%" }}>
      {docsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="API 文档加载失败"
          description={getRequestErrorDescription(docsQuery.error, "当前无法获取完整 API 文档。")}
          action={<Button onClick={() => void docsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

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
              <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                {activeSection.summary}
              </Typography.Paragraph>
              {activeSection.content_markdown?.trim() ? (
                <div className="developer-markdown">
                  <ReactMarkdown remarkPlugins={[remarkGfm]} components={markdownComponents}>
                    {activeSection.content_markdown}
                  </ReactMarkdown>
                </div>
              ) : (
                <>
                  <ul className="api-platform-bullet-list">
                    {activeSection.bullets.map((item) => (
                      <li key={item}>{item}</li>
                    ))}
                  </ul>
                  <CodePreview title="代码示例" code={activeSection.code_example} theme="light" />
                </>
              )}
            </Space>
          ) : (
            <Empty description={documentationUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "当前筛选条件下暂无匹配章节。"} />
          )}
        </ProCard>
      </ProCard>

      <ProTable<APIRegistryEntry>
        rowKey="id"
        search={false}
        options={false}
        headerTitle="注册中心完整接口文档"
        dataSource={registryItems}
        loading={docsQuery.isLoading && !documentationUnavailable}
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        locale={{ emptyText: documentationUnavailable ? "平台服务暂不可达，正在等待自动恢复" : docsQuery.isLoading ? "注册中心加载中" : "当前暂无注册能力" }}
        columns={[
          { title: "能力名称", dataIndex: "name_zh", width: 220, render: (_, record) => <HorizontalText value={record.name_zh} strong maxWidth={180} /> },
          { title: "协议", dataIndex: "protocol", width: 120, render: (_, record) => <Tag>{record.protocol}</Tag> },
          { title: "动作", width: 150, render: (_, record) => <Tag color={record.protocol === "REST" ? "blue" : "purple"}>{endpointAction(record)}</Tag> },
          { title: "分组", dataIndex: "group", width: 160, render: (_, record) => <Tag>{record.group}</Tag> },
          {
            title: "路径 / 通道 / Topic",
            width: 320,
            render: (_, record) => <HorizontalText value={endpointTarget(record)} maxWidth={280} copyable />,
          },
          {
            title: "接口说明",
            dataIndex: "description",
            width: 320,
            render: (_, record) => <HorizontalText value={record.description} maxWidth={280} />,
          },
          {
            title: "文档覆盖项",
            width: 260,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                <Tag color="blue">接口说明</Tag>
                <Tag color={parameterRows(record).length ? "cyan" : "default"}>参数定义</Tag>
                <Tag color="green">返回格式</Tag>
                <Tag color="gold">错误码</Tag>
                <Tag color="purple">调用示例</Tag>
              </Space>
            ),
          },
          {
            title: "状态",
            width: 200,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                <Tag color={record.status === "available" ? "success" : "default"}>{record.status === "available" ? "可执行" : "待接入"}</Tag>
                {record.requires_broker ? <Tag color="orange">需Broker</Tag> : null}
                {record.requires_hardware ? <Tag color="volcano">需硬件</Tag> : null}
              </Space>
            ),
          },
          { title: "能力标签", width: 220, render: (_, record) => record.tags.join(" / ") },
          {
            title: "操作",
            width: 140,
            fixed: "right",
            render: (_, record) => (
              <Button type="link" onClick={() => setSelectedEntry(record)}>
                查看完整说明
              </Button>
            ),
          },
        ]}
      />

      <ProTable<APIErrorCode>
        rowKey="code"
        search={false}
        options={false}
        headerTitle="错误码说明"
        dataSource={documentation?.error_codes ?? []}
        loading={docsQuery.isLoading && !documentationUnavailable}
        pagination={false}
        locale={{ emptyText: documentationUnavailable ? "平台服务暂不可达，正在等待自动恢复" : docsQuery.isLoading ? "错误码加载中" : "当前暂无错误码说明" }}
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
              <Button key={path} disabled={documentationUnavailable} onClick={() => navigate(path)}>
                {path}
              </Button>
            ))}
          </div>
        ) : (
          <Empty description={documentationUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "当前没有可用的快速调试入口"} />
        )}
      </ProCard>

      <Drawer
        className="api-platform-page"
        open={Boolean(visibleSelectedEntry)}
        width={980}
        title={visibleSelectedEntry ? `${visibleSelectedEntry.name_zh}完整说明` : "接口完整说明"}
        onClose={() => setSelectedEntry(null)}
      >
        {visibleSelectedEntry ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <ProDescriptions
              column={2}
              dataSource={visibleSelectedEntry}
              columns={[
                { title: "接口名称", dataIndex: "name_zh" },
                { title: "协议", dataIndex: "protocol", render: (_, record) => <Tag>{record.protocol}</Tag> },
                { title: "请求动作", render: (_, record) => endpointAction(record) },
                { title: "分组", dataIndex: "group" },
                { title: "鉴权方式", dataIndex: "auth_type" },
                { title: "工作空间", render: (_, record) => (record.workspace_required ? "继承当前工作空间" : "不要求工作空间") },
                { title: "路径 / 通道 / Topic", render: (_, record) => endpointTarget(record), copyable: true, span: 2 },
                { title: "接口说明", dataIndex: "description", span: 2 },
                { title: "标签", render: (_, record) => record.tags.join(" / "), span: 2 },
              ]}
            />

            <ProTable<APIParameterField>
              rowKey={(record) => `${record.in}-${record.name}`}
              search={false}
              options={false}
              pagination={false}
              headerTitle="参数定义"
              dataSource={parameterRows(visibleSelectedEntry)}
              locale={{ emptyText: "当前接口无路径、查询、Header 或请求体参数；仍需携带全局鉴权信息。" }}
              scroll={{ x: "max-content" }}
              columns={[
                { title: "参数名", dataIndex: "name", width: 180 },
                { title: "中文名", dataIndex: "label", width: 180 },
                { title: "位置", dataIndex: "in", width: 120, render: (_, record) => <Tag>{record.in}</Tag> },
                { title: "类型", dataIndex: "type", width: 120 },
                { title: "必填", dataIndex: "required", width: 100, render: (_, record) => (record.required ? <Tag color="red">必填</Tag> : <Tag>可选</Tag>) },
                { title: "默认值", dataIndex: "default_value", width: 180, render: (_, record) => record.default_value || "-" },
                { title: "可选值", dataIndex: "options", width: 220, render: (_, record) => (record.options?.length ? record.options.join(" / ") : "-") },
                { title: "说明", dataIndex: "description", width: 260, render: (_, record) => record.description || "按接口业务字段定义传入。" },
              ]}
            />

            <CodePreview title="调用示例" code={endpointRequestExample(visibleSelectedEntry)} theme="light" />
            <CodePreview title="返回格式 / 示例" code={endpointResponseExample(visibleSelectedEntry)} theme="light" />
            <CodePreview title="错误码" code={endpointErrorCodeExample(documentation?.error_codes ?? [])} language="json" theme="light" />
          </Space>
        ) : null}
      </Drawer>
    </Space>
  );
}
