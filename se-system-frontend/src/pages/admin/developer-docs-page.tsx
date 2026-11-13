import {
  BookOutlined,
  RocketOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { Empty, Input, Space, Tag, Tree, Typography } from 'antd'
import { useMemo, useState } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'

import { CodePreview } from '../../components/common/code-preview'
import apiDoc from '../../content/developer-docs/api.md?raw'
import authDoc from '../../content/developer-docs/auth.md?raw'
import bestPracticeDoc from '../../content/developer-docs/best-practice.md?raw'
import componentsDoc from '../../content/developer-docs/components.md?raw'
import deviceDoc from '../../content/developer-docs/device.md?raw'
import faqDoc from '../../content/developer-docs/faq.md?raw'
import quickstartDoc from '../../content/developer-docs/quickstart.md?raw'

type DocSectionKey =
  | "quickstart"
  | "auth"
  | "device"
  | "api"
  | "components"
  | "best-practice"
  | "faq";

interface DocSection {
  key: DocSectionKey;
  title: string;
  summary: string;
  tags: string[];
  content: string;
}

const docSections: DocSection[] = [
  {
    key: "quickstart",
    title: "快速入门",
    summary: "完成账号准备、在线调试、SDK 选择与首个设备查询。",
    tags: ["入门", "账号", "SDK"],
    content: quickstartDoc,
  },
  {
    key: "auth",
    title: "认证与鉴权",
    summary: "说明登录、刷新令牌、角色权限与工作空间隔离。",
    tags: ["认证", "JWT", "RBAC"],
    content: authDoc,
  },
  {
    key: "device",
    title: "设备接入说明",
    summary: "介绍设备模型、ProductKey、实时状态通道与控制接口。",
    tags: ["设备接入", "ProductKey", "WebSocket"],
    content: deviceDoc,
  },
  {
    key: "api",
    title: "API文档",
    summary: "统一说明分页、筛选、状态码与错误返回结构。",
    tags: ["API", "分页", "错误码"],
    content: apiDoc,
  },
  {
    key: "components",
    title: "组件文档",
    summary: "说明 UI组件库、智能家居专用组件区与 Amis 低代码子系统接入方式。",
    tags: ["组件库", "Amis", "低代码"],
    content: componentsDoc,
  },
  {
    key: "best-practice",
    title: "最佳实践",
    summary: "总结工作空间隔离、接口命名、长文本显示与表格交互规范。",
    tags: ["最佳实践", "工作空间", "列表规范"],
    content: bestPracticeDoc,
  },
  {
    key: "faq",
    title: "常见问题",
    summary: "收录本地联调、令牌刷新、设备权限矩阵等高频问答。",
    tags: ["FAQ", "联调", "排障"],
    content: faqDoc,
  },
];

type MarkdownLanguage = 'json' | 'javascript' | 'typescript' | 'python' | 'html' | 'css' | 'markdown' | 'shell' | 'plaintext';

const markdownLanguageMap: Record<string, MarkdownLanguage> = {
  bash: 'shell',
  css: 'css',
  html: 'html',
  javascript: 'javascript',
  js: 'javascript',
  json: 'json',
  markdown: 'markdown',
  md: 'markdown',
  plaintext: 'plaintext',
  py: 'python',
  python: 'python',
  shell: 'shell',
  sh: 'shell',
  ts: 'typescript',
  tsx: 'typescript',
  typescript: 'typescript',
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
  code: ({ className, children, node, ...props }) => {
    void node;
    if (!className?.startsWith("language-")) {
      return (
        <Typography.Text code {...props}>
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

// 合同第40条：开发者文档中心必须展示入门、API、组件、最佳实践与 FAQ 多章节内容。
export function DeveloperDocsPage() {
  const [keyword, setKeyword] = useState("");
  const [selectedKey, setSelectedKey] = useState<DocSectionKey>("quickstart");

  const filteredSections = useMemo(() => {
    const value = keyword.trim().toLowerCase();
    return docSections.filter((item) => {
      if (!value) {
        return true;
      }
      return (
        item.title.toLowerCase().includes(value) ||
        item.summary.toLowerCase().includes(value) ||
        item.tags.some((tag) => tag.toLowerCase().includes(value)) ||
        item.content.toLowerCase().includes(value)
      );
    });
  }, [keyword]);

  const selectedSection =
    filteredSections.find((item) => item.key === selectedKey) ??
    filteredSections[0] ??
    null;

  const treeData = useMemo(
    () =>
      filteredSections.map((section) => ({
        key: section.key,
        title: (
          <div className="developer-doc-tree-node">
            <Space size={8} className="developer-doc-tree-node__title">
              <BookOutlined />
              <Typography.Text ellipsis={{ tooltip: section.title }}>{section.title}</Typography.Text>
            </Space>
            <Typography.Text type="secondary" className="developer-doc-tree-node__summary" ellipsis={{ tooltip: section.summary }}>
              {section.summary}
            </Typography.Text>
          </div>
        ),
      })),
    [filteredSections],
  );

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "文档章节",
            value: docSections.length,
            suffix: "节",
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前章节",
            value: selectedSection?.title ?? "暂无匹配章节",
            description: "支持目录切换与搜索",
          }}
        />
        <StatisticCard
          statistic={{
            title: "核心体系覆盖",
            value: "5类",
            description: "快速入门 / API文档 / 组件文档 / 最佳实践 / FAQ",
          }}
        />
        <StatisticCard
          statistic={{
            title: "文档体系",
            value: "完整",
            description: "多章节开发者文档中心",
          }}
        />
      </div>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="28%"
          title="文档目录"
          extra={
            <Tag color="processing">
              多章节目录
            </Tag>
          }
        >
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Input
              allowClear
              placeholder="搜索章节、标签或主题"
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
            />
            {filteredSections.length ? (
              <Tree
                blockNode
                showLine
                className="developer-doc-tree"
                selectedKeys={selectedSection ? [selectedSection.key] : []}
                treeData={treeData}
                onSelect={(keys) => {
                  const nextKey = keys[0];
                  if (typeof nextKey === "string") {
                    setSelectedKey(nextKey as DocSectionKey);
                  }
                }}
              />
            ) : (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="未找到匹配的文档章节" />
            )}
          </Space>
        </ProCard>

        <ProCard
          colSpan="72%"
          title={selectedSection?.title ?? "文档正文"}
          extra={
            <Space size={8}>
              <Tag icon={<RocketOutlined />} color="blue">
                开发者文档中心
              </Tag>
            </Space>
          }
        >
          {selectedSection ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                {selectedSection.summary}
              </Typography.Paragraph>

              <div className="developer-markdown">
                <ReactMarkdown remarkPlugins={[remarkGfm]} components={markdownComponents}>
                  {selectedSection.content}
                </ReactMarkdown>
              </div>
            </Space>
          ) : (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description="当前关键字下暂无文档正文可展示"
            />
          )}
        </ProCard>
      </ProCard>
    </Space>
  );
}
