import { EyeOutlined, SendOutlined } from "@ant-design/icons";
import {
  ProCard,
  ProDescriptions,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Button, Drawer, Space, Tag, Typography } from "antd";
import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";

import { CodePreview } from "../../components/common/code-preview";
import { HorizontalText } from "../../components/common/horizontal-text";
import { getAPIRESTCatalog } from "../../services/api-platform";
import type { APIEndpointItem } from "../../types/api";

interface RestFilters {
  keyword: string;
  group: string;
  method: string;
}

// 合同第17条：RESTful 接口文档页必须展示注册目录、鉴权说明、请求结构并可一键跳转调试器。
export function ApiRestPage() {
  const navigate = useNavigate();
  const [filters, setFilters] = useState<RestFilters>({
    keyword: "",
    group: "",
    method: "",
  });
  const [selectedItem, setSelectedItem] = useState<APIEndpointItem | null>(null);

  const catalogQuery = useQuery({
    queryKey: ["api-platform", "rest"],
    queryFn: getAPIRESTCatalog,
  });

  const catalog = catalogQuery.data;
  const filteredItems = useMemo(() => {
    const keyword = filters.keyword.trim().toLowerCase();

    return (catalog?.items ?? []).filter((item) => {
      const matchesKeyword =
        !keyword ||
        [item.name, item.path, item.description, item.group, item.tags.join(" ")]
          .join(" ")
          .toLowerCase()
          .includes(keyword);

      const matchesGroup = !filters.group || item.group === filters.group;
      const matchesMethod = !filters.method || item.method === filters.method;

      return matchesKeyword && matchesGroup && matchesMethod;
    });
  }, [catalog?.items, filters]);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "接口总数", value: catalog?.items.length ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "接口分组", value: catalog?.groups.length ?? 0, suffix: "类" }} />
        <StatisticCard statistic={{ title: "鉴权方式", value: "Bearer", description: catalog?.auth_header ?? "-" }} />
        <StatisticCard statistic={{ title: "筛选结果", value: filteredItems.length, suffix: "个" }} />
      </div>

      <ProCard title="RESTful接口说明">
        <Typography.Text type="secondary">
          当前页面统一展示平台注册中心中的 REST 接口目录、鉴权说明、参数结构与请求响应示例，并可一键跳转至 API 在线调试工具执行真实联调。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{
            searchConfig: {
              submitText: "接口筛选",
              resetText: "重置条件",
            },
          }}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              group: values.group ?? "",
              method: values.method ?? "",
            });
            return true;
          }}
        >
          <ProFormText name="keyword" label="关键字" placeholder="接口名称 / 路径 / 说明 / 标签" />
          <ProFormSelect
            name="group"
            label="分组"
            placeholder="全部分组"
            options={(catalog?.groups ?? []).map((group) => ({ label: group, value: group }))}
          />
          <ProFormSelect
            name="method"
            label="方法"
            placeholder="全部方法"
            options={["GET", "POST", "PUT", "PATCH", "DELETE"].map((method) => ({ label: method, value: method }))}
          />
        </QueryFilter>
      </ProCard>

      <ProTable<APIEndpointItem>
        rowKey="id"
        search={false}
        options={false}
        loading={catalogQuery.isLoading}
        dataSource={filteredItems}
        headerTitle="RESTful接口目录"
        pagination={false}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "接口名称",
            dataIndex: "name",
            width: 180,
            render: (_, record) => <HorizontalText value={record.name} strong maxWidth={160} />,
          },
          {
            title: "分组",
            dataIndex: "group",
            width: 180,
            render: (_, record) => <Tag>{record.group}</Tag>,
          },
          {
            title: "请求方法",
            dataIndex: "method",
            width: 120,
            render: (_, record) => (
              <Tag color={record.method === "GET" ? "blue" : record.method === "POST" ? "green" : "purple"}>{record.method}</Tag>
            ),
          },
          {
            title: "接口路径",
            dataIndex: "path",
            width: 260,
            render: (_, record) => <HorizontalText value={record.path} maxWidth={220} copyable />,
          },
          {
            title: "状态",
            dataIndex: "status",
            width: 120,
            render: (_, record) => <Tag color={record.status === "available" ? "success" : "default"}>{record.status === "available" ? "当前可调试" : "预留扩展"}</Tag>,
          },
          {
            title: "工作空间",
            dataIndex: "workspace_required",
            width: 120,
            render: (_, record) => <Tag color={record.workspace_required ? "gold" : "default"}>{record.workspace_required ? "必需" : "可选"}</Tag>,
          },
          {
            title: "说明",
            dataIndex: "description",
            width: 260,
            render: (_, record) => <HorizontalText value={record.description} maxWidth={220} />,
          },
          {
            title: "标签",
            dataIndex: "tags",
            width: 220,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                {record.tags.map((tag) => (
                  <Tag key={tag}>{tag}</Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "操作",
            key: "option",
            width: 180,
            fixed: "right",
            render: (_, record) => (
              <Space size={8}>
                <Button type="link" icon={<EyeOutlined />} onClick={() => setSelectedItem(record)}>
                  查看详情
                </Button>
                <Button
                  type="link"
                  icon={<SendOutlined />}
                  onClick={() => navigate("/admin/api/debugger", { state: { entryId: record.id } })}
                >
                  进入调试
                </Button>
              </Space>
            ),
          },
        ]}
      />

      <Drawer open={Boolean(selectedItem)} width={780} title={selectedItem?.name ?? "接口详情"} onClose={() => setSelectedItem(null)}>
        {selectedItem ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <ProDescriptions
              column={2}
              dataSource={selectedItem}
              columns={[
                { title: "接口名称", dataIndex: "name" },
                { title: "分组", dataIndex: "group" },
                { title: "请求方法", dataIndex: "method" },
                { title: "鉴权方式", dataIndex: "auth_type" },
                { title: "接口路径", dataIndex: "path", copyable: true, span: 2 },
                {
                  title: "状态",
                  span: 1,
                  render: () => <Tag color={selectedItem.status === "available" ? "success" : "default"}>{selectedItem.status}</Tag>,
                },
                {
                  title: "工作空间",
                  span: 1,
                  render: () => (selectedItem.workspace_required ? "当前工作空间必需" : "无需工作空间"),
                },
                { title: "标签", dataIndex: "tags", render: (_, record) => record.tags.join(" / "), span: 2 },
                { title: "说明", dataIndex: "description", span: 2 },
                {
                  title: "能力标签",
                  span: 2,
                  render: () => selectedItem.tags.join(" / "),
                },
              ]}
            />
            <CodePreview title="参数结构" code={JSON.stringify(selectedItem.request_schema, null, 2)} language="json" />
            <CodePreview title="请求示例" code={selectedItem.request_example} />
            <CodePreview title="响应示例" code={selectedItem.response_example} />
          </Space>
        ) : null}
      </Drawer>
    </Space>
  );
}
