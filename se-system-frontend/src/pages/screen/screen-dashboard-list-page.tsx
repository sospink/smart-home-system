import { DeleteOutlined, EyeOutlined, PlusOutlined, SettingOutlined } from "@ant-design/icons";
import { ModalForm, PageContainer, ProFormText, ProFormTextArea, ProTable, type ActionType, type ProColumns } from "@ant-design/pro-components";
import { Alert, App, Button, Popconfirm, Space, Tag, Typography } from "antd";
import { useMemo, useRef, useState } from "react";

import { goviewRequest, type GoviewResponse } from "../../lib/goview-request";
import { getRequestErrorDescription } from "../../lib/request";

interface GoviewProjectItem {
  id: string;
  projectName: string;
  state: number;
  indexImage?: string;
  remarks?: string;
  createUserId: number;
  createTime: string;
  hasContent?: boolean;
  detailStatus?: "ready" | "empty" | "error";
}

interface GoviewProjectListData {
  list: GoviewProjectItem[];
  total: number;
}

interface GoviewProjectDetailData extends GoviewProjectItem {
  content?: string;
}

interface GoviewSSOTicketData {
  ticket: string;
  expiresIn: number;
}

interface GoviewCreateProjectValues {
  projectName: string;
  remarks?: string;
}

const GOVIEW_URL = (import.meta.env.VITE_GOVIEW_URL ?? "http://localhost:3001").replace(/\/$/, "");
const GOVIEW_FORMAL_COMPONENTS = ["房间状态舱", "设备在线率胶囊矩阵", "场景联动时间轴", "安防告警脉冲面板", "环境趋势图", "设备分布/排行图"] as const;
const GOVIEW_DEMO_FLOW = ["新建大屏", "进入设计器", "拖入正式演示组件", "保存并发布", "返回主平台预览"] as const;

function buildGoviewRedirectURL(ticket: string, redirect: string) {
  const search = new URLSearchParams({
    ticket,
    redirect,
  });

  return `${GOVIEW_URL}/#/sso?${search.toString()}`;
}

function buildGoviewDesignerPath(projectID: string) {
  return `/chart/home/${projectID}`;
}

function buildGoviewPreviewPath(projectID: string) {
  return `/chart/preview/${projectID}`;
}

// 合同第35/36/37/38条：主平台仅保留 GoView 项目入口与新标签页跳转，设计器和展示页由 GoView 子系统承接。
export function ScreenDashboardListPage() {
  const { message } = App.useApp();
  const actionRef = useRef<ActionType | null>(null);
  const [createVisible, setCreateVisible] = useState(false);

  const columns = useMemo<ProColumns<GoviewProjectItem>[]>(
    () => [
      {
        title: "项目名称",
        dataIndex: "projectName",
        width: 280,
        ellipsis: true,
        render: (_, record) => (
          <Space direction="vertical" size={2}>
            <Typography.Text strong ellipsis>
              {record.projectName}
            </Typography.Text>
            <Typography.Text type="secondary" ellipsis>
              项目 ID：{record.id}
            </Typography.Text>
          </Space>
        ),
      },
      {
        title: "发布状态",
        dataIndex: "state",
        width: 120,
        render: (_, record) =>
          record.state === 1 ? <Tag color="success">已发布</Tag> : <Tag color="default">未发布</Tag>,
      },
      {
        title: "画布状态",
        dataIndex: "hasContent",
        width: 140,
        render: (_, record) => {
          if (record.detailStatus === "error") {
            return <Tag color="warning">待复核</Tag>;
          }

          return record.hasContent ? <Tag color="processing">已配置画布</Tag> : <Tag color="default">空画布</Tag>;
        },
      },
      {
        title: "项目备注",
        dataIndex: "remarks",
        width: 260,
        ellipsis: true,
        render: (_, record) => (
          <Typography.Text ellipsis={{ tooltip: record.remarks || "未填写项目备注" }}>
            {record.remarks || "未填写项目备注"}
          </Typography.Text>
        ),
      },
      {
        title: "创建时间",
        dataIndex: "createTime",
        width: 220,
        search: false,
      },
      {
        title: "操作",
        key: "option",
        width: 220,
        fixed: "right",
        search: false,
        render: (_, record) => [
          <Button key="design" type="link" icon={<SettingOutlined />} onClick={() => void openGoviewTab(buildGoviewDesignerPath(record.id))}>
            设计
          </Button>,
          <Button
            key="preview"
            type="link"
            icon={<EyeOutlined />}
            disabled={record.state !== 1 || record.hasContent !== true}
            onClick={() => void openPreview(record)}
          >
            预览
          </Button>,
          <Popconfirm
            key="delete"
            title="确认删除该大屏项目吗？"
            okText="删除"
            cancelText="取消"
            onConfirm={() => void handleDelete(record.id)}
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>,
        ],
      },
    ],
    [],
  );

  async function fetchSSOTicket() {
    const response = await goviewRequest.post<GoviewResponse<GoviewSSOTicketData>>("/sys/sso-ticket");
    if (response.data.code !== 200) {
      throw new Error(response.data.message || "获取 GoView 单点登录票据失败");
    }

    return response.data.data.ticket;
  }

  async function openGoviewTab(redirect: string) {
    const nextTab = window.open("", "_blank");
    if (!nextTab) {
      message.warning("浏览器阻止了新标签页打开，请允许弹窗后重试");
      return;
    }

    try {
      const ticket = await fetchSSOTicket();
      nextTab.location.href = buildGoviewRedirectURL(ticket, redirect);
      nextTab.focus();
    } catch (error) {
      nextTab.close();
      message.error(getRequestErrorDescription(error, "打开 GoView 页面失败"));
    }
  }

  async function fetchProjectDetail(projectID: string) {
    const response = await goviewRequest.get<GoviewResponse<GoviewProjectDetailData>>("/project/getData", {
      params: { projectId: projectID },
    });
    if (response.data.code !== 200) {
      throw new Error(response.data.message || "获取 GoView 项目详情失败");
    }

    return response.data.data;
  }

  async function enrichProjectsWithCanvasStatus(projects: GoviewProjectItem[]) {
    const detailResults = await Promise.allSettled(
      projects.map(async (project) => {
        const detail = await fetchProjectDetail(project.id);
        return {
          ...project,
          hasContent: Boolean(detail.content?.trim()),
          detailStatus: Boolean(detail.content?.trim()) ? ("ready" as const) : ("empty" as const),
        };
      }),
    );

    return detailResults.map((result, index) => {
      if (result.status === "fulfilled") {
        return result.value;
      }

      return {
        ...projects[index],
        hasContent: false,
        detailStatus: "error" as const,
      };
    });
  }

  async function openPreview(record: GoviewProjectItem) {
    try {
      const projectDetail = await fetchProjectDetail(record.id);
      const hasContent = Boolean(projectDetail.content?.trim());
      if (projectDetail.state !== 1) {
        message.warning("当前大屏项目尚未发布，已为你打开设计器");
        await openGoviewTab(buildGoviewDesignerPath(record.id));
        return;
      }

      if (!hasContent) {
        message.warning("当前大屏项目还没有可预览的画布内容，已为你打开设计器");
        await openGoviewTab(buildGoviewDesignerPath(record.id));
        return;
      }

      await openGoviewTab(buildGoviewPreviewPath(record.id));
    } catch (error) {
      message.error(getRequestErrorDescription(error, "打开 GoView 预览页失败"));
    }
  }

  async function handleDelete(projectID: string) {
    try {
      const response = await goviewRequest.delete<GoviewResponse<GoviewProjectItem>>("/project/delete", {
        params: { ids: projectID },
      });
      if (response.data.code !== 200) {
        message.error(response.data.message || "删除 GoView 项目失败");
        return;
      }

      message.success("删除 GoView 项目成功");
      actionRef.current?.reload();
    } catch (error) {
      message.error(getRequestErrorDescription(error, "删除 GoView 项目失败"));
    }
  }

  async function handleCreate(values: GoviewCreateProjectValues) {
    const nextTab = window.open("", "_blank");
    if (!nextTab) {
      message.warning("浏览器阻止了新标签页打开，请允许弹窗后重试");
      return false;
    }

    try {
      const createResponse = await goviewRequest.post<GoviewResponse<GoviewProjectItem>>("/project/create", {
        projectName: values.projectName,
        remarks: values.remarks,
        indexImage: "",
      });
      if (createResponse.data.code !== 200) {
        nextTab.close();
        message.error(createResponse.data.message || "创建 GoView 项目失败");
        return false;
      }

      const ticket = await fetchSSOTicket();
      nextTab.location.href = buildGoviewRedirectURL(ticket, buildGoviewDesignerPath(createResponse.data.data.id));
      nextTab.focus();

      message.success("创建 GoView 项目成功，已为你打开设计器");
      setCreateVisible(false);
      actionRef.current?.reload();
      return true;
    } catch (error) {
      nextTab.close();
      message.error(getRequestErrorDescription(error, "创建 GoView 项目失败"));
      return false;
    }
  }

  return (
    <PageContainer
      header={{
        title: "智慧家居数字大屏",
        subTitle: "当前主平台保留 GoView 项目入口，并支持新标签页打开独立设计器与预览页。",
        tags: [<Tag key="goview" color="processing">GoView 子系统</Tag>],
      }}
    >
      <Alert
        showIcon
        type="info"
        message="大屏交付收口中"
        description={(
          <Space direction="vertical" size={4}>
            <Typography.Text>
              推荐正式演示路径：{GOVIEW_DEMO_FLOW.join(" → ")}
            </Typography.Text>
            <Typography.Text>
              正式演示组件集：{GOVIEW_FORMAL_COMPONENTS.join("、")}
            </Typography.Text>
          </Space>
        )}
        style={{ marginBottom: 16 }}
      />

      <ProTable<GoviewProjectItem>
        actionRef={actionRef}
        rowKey="id"
        columns={columns}
        scroll={{ x: 1180 }}
        search={false}
        pagination={{
          pageSize: 10,
          showSizeChanger: true,
        }}
        toolBarRender={() => [
          <Button key="create" type="primary" icon={<PlusOutlined />} onClick={() => setCreateVisible(true)}>
            新建大屏
          </Button>,
        ]}
        request={async (params) => {
          try {
            const response = await goviewRequest.get<GoviewResponse<GoviewProjectListData>>("/project/list", {
              params: {
                page: params.current,
                pageSize: params.pageSize,
              },
            });

            if (response.data.code !== 200) {
              message.error(response.data.message || "查询 GoView 项目列表失败");
              return {
                data: [],
                success: false,
                total: 0,
              };
            }

            return {
              data: await enrichProjectsWithCanvasStatus(response.data.data.list),
              success: true,
              total: response.data.data.total,
            };
          } catch (error) {
            message.error(getRequestErrorDescription(error, "查询 GoView 项目列表失败"));
            return {
              data: [],
              success: false,
              total: 0,
            };
          }
        }}
      />

      <ModalForm<GoviewCreateProjectValues>
        title="新建大屏"
        open={createVisible}
        modalProps={{
          destroyOnClose: true,
          onCancel: () => setCreateVisible(false),
        }}
        onFinish={handleCreate}
      >
        <ProFormText
          name="projectName"
          label="项目名称"
          rules={[{ required: true, message: "请输入项目名称" }]}
          placeholder="请输入 GoView 大屏项目名称"
        />
        <ProFormTextArea
          name="remarks"
          label="项目备注"
          fieldProps={{ rows: 4, maxLength: 200, showCount: true }}
          placeholder="请输入大屏备注，便于后续区分项目用途"
        />
      </ModalForm>
    </PageContainer>
  );
}
