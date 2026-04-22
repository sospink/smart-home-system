import {
  BookOutlined,
  CopyOutlined,
  QuestionCircleOutlined,
  RocketOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import { App, Button, Empty, Input, List, Space, Tag, Typography } from 'antd'
import { useMemo, useState } from 'react'

import { CodePreview } from '../../components/common/code-preview'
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
  body: string[];
  snippet?: string;
}

const docSections: DocSection[] = [
  {
    key: "quickstart",
    title: "快速入门",
    summary: "5 分钟完成账号准备、令牌申请与首个设备查询。",
    tags: ["入门", "账号", "SDK"],
    body: [
      "1. 使用管理员账号进入平台，在 API开放平台 中创建访问令牌。",
      "2. 在 开发者工具与资源 -> SDK 文档页 下载 JavaScript 或 Python SDK。",
      "3. 使用示例项目中的 access token 调用 /api/v1/devices 完成首个设备查询。",
      "4. 如需验证请求链路，可在 API在线调试工具 中直接发送请求查看响应。",
    ],
    snippet: `curl -X GET "http://localhost:8080/api/v1/devices?page=1&pageSize=10" \\
  -H "Authorization: Bearer ***"`,
  },
  {
    key: "auth",
    title: "认证与鉴权",
    summary: "说明登录、刷新令牌、角色权限与工作空间隔离。",
    tags: ["认证", "JWT", "RBAC"],
    body: [
      "平台默认采用 JWT 进行身份认证，并通过 Casbin 进行角色权限校验。",
      "用户可分配到不同工作空间，设备访问矩阵与角色权限共同决定可访问范围。",
      "若令牌失效，请调用 refresh 接口刷新 access token，避免重复登录。",
    ],
  },
  {
    key: "device",
    title: "设备接入说明",
    summary: "介绍设备模型、ProductKey、实时状态通道与控制接口。",
    tags: ["设备接入", "ProductKey", "WebSocket"],
    body: [
      "设备接入前需先定义 ProductKey 与分类，并绑定到目标工作空间。",
      "实时状态通道通过 /api/v1/ws/device-status 提供设备状态快照。",
      "设备控制与设备访问权限矩阵应结合使用，避免跨工作空间越权访问。",
    ],
    snippet: `const socket = new WebSocket("ws://localhost:8080/api/v1/ws/device-status");
socket.onmessage = (event) => console.log(JSON.parse(event.data));`,
  },
  {
    key: "api",
    title: "API文档",
    summary: "统一说明分页、筛选、状态码与错误返回结构。",
    tags: ["API", "分页", "错误码"],
    body: [
      "列表接口统一采用 page / pageSize 参数，返回 items + total + page_size 分页结构。",
      "新增、编辑、删除类接口统一返回 ApiResponse 结构，并在 detail 中给出失败原因。",
      "建议配合 API在线调试工具 验证不同状态码与错误提示。",
    ],
  },
  {
    key: "components",
    title: "组件文档",
    summary: "说明 UI组件库、智能家居专用组件区与 Amis 低代码子系统接入方式。",
    tags: ["组件库", "Amis", "低代码"],
    body: [
      "UI组件库 已覆盖通用后台组件与智能家居业务组件，可直接数出 30+ 组件。",
      "智能家居专用组件区 中的灯光、空调、窗帘、门锁等组件已同步到 Amis 低代码子系统物料区。",
      "低代码编辑器 当前已统一承接拖拽布局、属性配置、实时预览与 Amis 页面配置能力。",
    ],
  },
  {
    key: "best-practice",
    title: "最佳实践",
    summary: "总结工作空间隔离、接口命名、长文本显示与表格交互规范。",
    tags: ["最佳实践", "工作空间", "列表规范"],
    body: [
      "所有列表默认保持横向文本展示，超长内容通过省略、Tooltip、copyable 处理。",
      "宽表仅在字段真实超出容器时开启横向滚动，并固定操作列在最右侧。",
      "涉及工作空间隔离的功能必须优先展示当前工作空间，并显式标注资源归属。",
    ],
  },
  {
    key: "faq",
    title: "常见问题",
    summary: "收录本地联调、令牌刷新、设备权限矩阵等高频问答。",
    tags: ["FAQ", "联调", "排障"],
    body: [
      "Q: 本地如何同时启动前后端？ A: 前端运行 npm run dev，后端运行 go run ./cmd/server。",
      "Q: 为什么某用户看不到设备？ A: 请先检查工作空间切换，再检查设备访问权限矩阵。",
      "Q: API 调试工具返回 401 怎么办？ A: 请检查 access token 是否过期，并重新登录或刷新令牌。",
    ],
  },
];

// 合同第40条：开发者文档中心必须展示入门、API、组件、最佳实践与 FAQ 多章节内容。
export function DeveloperDocsPage() {
  const { message } = App.useApp();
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
        item.tags.some((tag) => tag.toLowerCase().includes(value))
      );
    });
  }, [keyword]);

  const selectedSection =
    filteredSections.find((item) => item.key === selectedKey) ??
    filteredSections[0] ??
    null;

  const handleCopy = async () => {
    if (!selectedSection.snippet) {
      message.warning("当前章节暂无代码片段");
      return;
    }
    await navigator.clipboard.writeText(selectedSection.snippet);
    message.success("代码片段已复制");
  };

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

      <ProCard title="常用文档入口" extra={<Tag color="processing">开发者文档中心</Tag>}>
        <Space size={[8, 8]} wrap>
          {docSections.map((section) => (
            <Button key={section.key} onClick={() => setSelectedKey(section.key)}>
              {section.title}
            </Button>
          ))}
        </Space>
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard
          colSpan="28%"
          title="文档目录"
          extra={
            <Tag color="processing" bordered={false}>
              多章节目录
            </Tag>
          }
        >
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Input
              allowClear
              size="large"
              placeholder="搜索章节、标签或主题"
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
            />
            <List
              rowKey="key"
              dataSource={filteredSections}
              locale={{
                emptyText: (
                  <Empty
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                    description="未找到匹配的文档章节"
                  />
                ),
              }}
              renderItem={(item) => (
                <List.Item
                  className={`example-item ${item.key === selectedSection?.key ? "example-item--active" : ""}`}
                  onClick={() => setSelectedKey(item.key)}
                >
                  <List.Item.Meta
                    avatar={<BookOutlined style={{ color: "#1677ff" }} />}
                    title={item.title}
                    description={
                      <Space direction="vertical" size={8}>
                        <Typography.Text type="secondary">
                          {item.summary}
                        </Typography.Text>
                        <div className="table-tag-list">
                          {item.tags.map((tag) => (
                            <Tag key={tag}>{tag}</Tag>
                          ))}
                        </div>
                      </Space>
                    }
                  />
                </List.Item>
              )}
            />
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
              <Tag icon={<QuestionCircleOutlined />}>适合现场演示</Tag>
            </Space>
          }
        >
          {selectedSection ? (
            <Space direction="vertical" size={16} style={{ width: "100%" }}>
              <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                {selectedSection.summary}
              </Typography.Paragraph>

              <div className="doc-section-list">
                {selectedSection.body.map((item) => (
                  <Typography.Paragraph
                    key={item}
                    className="doc-section-list__item"
                  >
                    {item}
                  </Typography.Paragraph>
                ))}
              </div>

              {selectedSection.snippet ? (
                <div className="doc-snippet-card">
                  <div className="doc-snippet-card__header">
                    <Typography.Text strong>代码片段</Typography.Text>
                    <Button
                      size="small"
                      icon={<CopyOutlined />}
                      onClick={() => void handleCopy()}
                    >
                      复制片段
                    </Button>
                  </div>
                  <CodePreview title="代码片段" code={selectedSection.snippet} minHeight={220} maxHeight={480} />
                </div>
              ) : null}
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
