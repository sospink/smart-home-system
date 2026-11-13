import { DeleteOutlined, EyeOutlined, PlusOutlined, ReloadOutlined, SettingOutlined } from "@ant-design/icons";
import { ModalForm, ProFormRadio, ProFormText, ProFormTextArea, ProTable, type ActionType, type ProColumns } from "@ant-design/pro-components";
import { Alert, App, Button, Empty, Popconfirm, Space, Tag, Typography } from "antd";
import { useRef, useState, useSyncExternalStore } from "react";

import { goviewRequest, type GoviewResponse } from "../../lib/goview-request";
import { chooseExternalNavigation } from "../../lib/external-navigation";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { resolveConfiguredBaseUrl, resolveSiblingServiceBaseUrl } from "../../lib/subsystem-url";

interface GoviewProjectItem {
  id: string;
  projectName: string;
  state: number;
  indexImage?: string;
  remarks?: string;
  createUserId: number;
  createTime: string;
  hasContent: boolean;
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
  templateCode: string;
}

const GOVIEW_URL = resolveConfiguredBaseUrl(
  import.meta.env.VITE_GOVIEW_URL,
  resolveSiblingServiceBaseUrl(import.meta.env.DEV ? 3001 : 18081),
);
const GOVIEW_SCREEN_TEMPLATES = [
  {
    label: "全屋运行总览",
    value: "whole-home-overview",
  },
  {
    label: "环境与能耗看板",
    value: "environment-energy",
  },
  {
    label: "安防与场景联动",
    value: "security-scene",
  },
] as const;

function formatDateTime(value?: string) {
  if (!value) {
    return "-";
  }

  return new Intl.DateTimeFormat("zh-CN", {
    hour12: false,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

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
  const { message, modal } = App.useApp();
  const actionRef = useRef<ActionType | null>(null);
  const [createRecoveryAt, setCreateRecoveryAt] = useState<number | null | undefined>();
  const [listError, setListError] = useState("");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const createVisible = platformReachable && createRecoveryAt !== undefined
    && createRecoveryAt === connectivity.lastRecoveredAt;

  const columns: ProColumns<GoviewProjectItem>[] = [
    {
      title: "项目名称",
      dataIndex: "projectName",
      width: 280,
      ellipsis: true,
      render: (_, record) => (
        <Typography.Text strong ellipsis={{ tooltip: record.projectName }}>
          {record.projectName}
        </Typography.Text>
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
      render: (_, record) =>
        record.hasContent ? <Tag color="processing">已配置画布</Tag> : <Tag color="default">空画布</Tag>,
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
      render: (_, record) => formatDateTime(record.createTime),
    },
    {
      title: "操作",
      key: "option",
      width: 260,
      fixed: "right",
      search: false,
      render: (_, record) => (
        <Space size={0} wrap={false}>
          <Button type="link" icon={<SettingOutlined />} onClick={() => void openGoviewTab(buildGoviewDesignerPath(record.id))}>
            设计
          </Button>
          <Button
            type="link"
            icon={<EyeOutlined />}
            disabled={record.state !== 1 || record.hasContent !== true}
            onClick={() => void openPreview(record)}
          >
            预览
          </Button>
          <Popconfirm
            title="确认删除该大屏项目吗？"
            okText="删除"
            cancelText="取消"
            onConfirm={() => void handleDelete(record.id)}
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  async function fetchSSOTicket() {
    if (!platformReachable) {
      throw new Error("平台服务暂不可达，当前无法打开大屏子系统");
    }

    const response = await goviewRequest.post<GoviewResponse<GoviewSSOTicketData>>("/sys/sso-ticket");
    if (response.data.code !== 200) {
      throw new Error(response.data.message || "获取 GoView 单点登录票据失败");
    }

    return response.data.data.ticket;
  }

  async function openGoviewTab(redirect: string) {
    try {
      const ticket = await fetchSSOTicket();
      const redirectURL = buildGoviewRedirectURL(ticket, redirect);
      chooseExternalNavigation(modal, redirectURL, "GoView");
    } catch (error) {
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
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法删除大屏项目");
      return;
    }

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
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法创建大屏项目");
      return false;
    }

    try {
      const createResponse = await goviewRequest.post<GoviewResponse<GoviewProjectItem>>("/project/create", {
        projectName: values.projectName,
        remarks: values.remarks,
        indexImage: "",
        templateCode: values.templateCode,
      });
      if (createResponse.data.code !== 200) {
        message.error(createResponse.data.message || "创建 GoView 项目失败");
        return false;
      }

      const ticket = await fetchSSOTicket();
      const redirectURL = buildGoviewRedirectURL(ticket, buildGoviewDesignerPath(createResponse.data.data.id));
      chooseExternalNavigation(modal, redirectURL, "GoView 设计器");

      message.success("创建 GoView 项目成功，已为你打开设计器");
      setCreateRecoveryAt(undefined);
      actionRef.current?.reload();
      return true;
    } catch (error) {
      message.error(getRequestErrorDescription(error, "创建 GoView 项目失败"));
      return false;
    }
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      {platformReachable && listError ? (
        <Alert
          showIcon
          type="error"
          message="大屏项目列表加载失败"
          description={listError}
          action={(
            <Button
              icon={<ReloadOutlined />}
              onClick={() => actionRef.current?.reload()}
            >
              重新加载
            </Button>
          )}
        />
      ) : null}
      {platformReachable ? (
        <ProTable<GoviewProjectItem>
          actionRef={actionRef}
          rowKey="id"
          columns={columns}
          scroll={{ x: 1180 }}
          search={false}
          locale={{
            emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="当前账号暂无大屏项目" />,
          }}
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
          }}
          toolBarRender={() => [
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setCreateRecoveryAt(connectivity.lastRecoveredAt)}
            >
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
                const errorMessage = response.data.message || "查询 GoView 项目列表失败";
                setListError(errorMessage);
                return {
                  data: [],
                  success: false,
                  total: 0,
                };
              }

              setListError("");
              return {
                data: response.data.data.list,
                success: true,
                total: response.data.data.total,
              };
            } catch (error) {
              setListError(getRequestErrorDescription(error, "查询 GoView 项目列表失败"));
              return {
                data: [],
                success: false,
                total: 0,
              };
            }
          }}
        />
      ) : (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description="平台服务恢复后将自动重新加载大屏项目"
        />
      )}

      <ModalForm<GoviewCreateProjectValues>
        title="新建大屏"
        open={createVisible}
        initialValues={{ templateCode: GOVIEW_SCREEN_TEMPLATES[0].value }}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setCreateRecoveryAt(undefined),
          okButtonProps: { disabled: !platformReachable },
        }}
        onFinish={handleCreate}
      >
        <ProFormText
          name="projectName"
          label="项目名称"
          rules={[{ required: true, message: "请输入项目名称" }]}
          placeholder="请输入 GoView 大屏项目名称"
        />
        <ProFormRadio.Group
          name="templateCode"
          label="预设布局模板"
          rules={[{ required: true, message: "请选择预设布局模板" }]}
          options={GOVIEW_SCREEN_TEMPLATES.map((template) => ({
            label: template.label,
            value: template.value,
          }))}
        />
        <ProFormTextArea
          name="remarks"
          label="项目备注"
          fieldProps={{ rows: 4, maxLength: 200, showCount: true }}
          placeholder="请输入大屏备注，便于后续区分项目用途"
        />
      </ModalForm>
    </Space>
  );
}
