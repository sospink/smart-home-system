import {
  CodeOutlined,
  ExportOutlined,
  EyeOutlined,
  MoreOutlined,
  RedoOutlined,
  RocketOutlined,
  SettingOutlined,
} from "@ant-design/icons";
import { ProCard, ProTable, type ActionType, type ProColumns } from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, App, Button, Dropdown, Empty, Skeleton, Space, Tag, Typography } from "antd";
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

import { LowCodeWorkflowStatus } from "../../components/common/low-code-workflow-status";
import { buildAmisLauncherUrl } from "../../lib/amis-links";
import { chooseExternalNavigation } from "../../lib/external-navigation";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getAmisProjectPage, resetAmisProjectPage } from "../../services/amis";
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from "../../services/projects";
import { useActiveProjectStore } from "../../stores/active-project-store";
import { useAuthStore } from "../../stores/auth-store";
import type { AppProjectItem } from "../../types/api";

type AmisHostMode = "editor" | "preview";

interface AmisSubsystemHostPageProps {
  mode: AmisHostMode;
}

function getModeLabel(mode: AmisHostMode) {
  return mode === "editor" ? "编辑器" : "预览";
}

function getStatusTag(status: AppProjectItem["status"]) {
  if (status === "published") {
    return <Tag color="success">已发布</Tag>;
  }

  if (status === "archived") {
    return <Tag color="default">已归档</Tag>;
  }

  return <Tag color="processing">草稿</Tag>;
}

function formatDateTime(value?: string | null) {
  if (!value) {
    return "--";
  }

  return value.replace("T", " ").replace(/\.\d+Z?$/, "").replace(/([+-]\d{2}:\d{2}|Z)$/, "");
}

// 合同第25条、第28条：主平台保留低代码项目入口与状态证据，完整 Amis 编辑器/预览由独立子系统新标签页承接。
export function AmisSubsystemHostPage({ mode }: AmisSubsystemHostPageProps) {
  const { message, modal } = App.useApp();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const actionRef = useRef<ActionType | null>(null);
  const [openingTarget, setOpeningTarget] = useState("");
  const requestedProjectId = Number(searchParams.get("projectId") ?? "0");
  const tenantCode = useAuthStore((state) => state.user?.tenant_code);
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId);
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const projectsQuery = useQuery({
    queryKey: getProjectOptionsQueryKey(tenantCode),
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
    enabled: platformReachable,
    staleTime: projectOptionsStaleTime,
  });

  const effectiveProjectId = useMemo(() => {
    const projects = platformReachable && !projectsQuery.isError
      ? projectsQuery.data?.items ?? []
      : [];
    if (requestedProjectId > 0 && projects.some((project) => project.id === requestedProjectId)) {
      return requestedProjectId;
    }

    if (activeProjectId && projects.some((project) => project.id === activeProjectId)) {
      return activeProjectId;
    }

    return projects[0]?.id ?? 0;
  }, [activeProjectId, platformReachable, projectsQuery.data?.items, projectsQuery.isError, requestedProjectId]);

  const projectPageQuery = useQuery({
    queryKey: ["amis-project-page", effectiveProjectId],
    queryFn: () => getAmisProjectPage(effectiveProjectId),
    enabled: platformReachable && effectiveProjectId > 0,
  });

  const resetMutation = useMutation({
    mutationFn: (projectId: number) => resetAmisProjectPage(projectId),
    onSuccess: () => {
      message.success("已恢复默认 Amis 页面");
      void queryClient.invalidateQueries({ queryKey: ["amis-project-page", effectiveProjectId] });
      actionRef.current?.reload();
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, "恢复默认 Amis 页面失败"));
    },
  });

  const isEditorMode = mode === "editor";
  const switchMode = isEditorMode ? "preview" : "editor";
  const switchLabel = isEditorMode ? "实时预览" : "低代码编辑";

  useEffect(() => {
    if (!projectsQuery.isLoading && effectiveProjectId > 0 && requestedProjectId !== effectiveProjectId) {
      setSearchParams({ projectId: String(effectiveProjectId) }, { replace: true });
    }
  }, [effectiveProjectId, projectsQuery.isLoading, requestedProjectId, setSearchParams]);

  useEffect(() => {
    if (effectiveProjectId > 0) {
      setActiveProjectId(effectiveProjectId);
    }
  }, [effectiveProjectId, setActiveProjectId]);

  function openAmisTab(projectId: number, targetMode: AmisHostMode) {
    const targetKey = `${targetMode}-${projectId}`;
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法打开低代码工作台");
      return;
    }
    if (openingTarget) {
      return;
    }

    const launchURL = buildAmisLauncherUrl(targetMode, projectId);
    setOpeningTarget(targetKey);
    chooseExternalNavigation(modal, launchURL, getModeLabel(targetMode));
    window.setTimeout(() => {
      setOpeningTarget("");
    }, 300);
  }

  function selectProject(projectId: number) {
    setActiveProjectId(projectId);
    setSearchParams({ projectId: String(projectId) }, { replace: true });
  }

  function confirmResetProject(projectId: number) {
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法恢复默认页面");
      return;
    }

    modal.confirm({
      title: "恢复默认页面",
      content: "当前项目已保存的页面结构将被默认页面替换，此操作不可撤销。",
      okText: "确认恢复",
      cancelText: "取消",
      okButtonProps: { danger: true },
      onOk: async () => {
        await resetMutation.mutateAsync(projectId);
      },
    });
  }

  const columns: ProColumns<AppProjectItem>[] = [
    {
      title: "应用项目",
      dataIndex: "name",
      width: 270,
      ellipsis: true,
      render: (_, record) => (
        <Space direction="vertical" size={4}>
          <Typography.Text strong ellipsis={{ tooltip: record.name }}>
            {record.name}
          </Typography.Text>
          <Space size={6} wrap={false}>
            <Typography.Text type="secondary" ellipsis={{ tooltip: record.project_code }}>
              {record.project_code}
            </Typography.Text>
            <Tag color={record.target_type === "H5" ? "blue" : "geekblue"}>{record.target_type}</Tag>
            {getStatusTag(record.status)}
          </Space>
          <Typography.Text type="secondary">
            最近更新：{formatDateTime(record.updated_at)}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: "模板来源",
      dataIndex: "template_name",
      width: 125,
      ellipsis: true,
      search: false,
      render: (_, record) => record.template_name || "自定义页面",
    },
    {
      title: "组件 / 模块",
      key: "component_count",
      width: 125,
      search: false,
      render: (_, record) => `${record.component_count} 组件 / ${record.module_count} 模块`,
    },
    {
      title: "负责人",
      dataIndex: "owner_name",
      width: 105,
      ellipsis: true,
      search: false,
      render: (_, record) => record.owner_name || "未指定",
    },
    {
      title: "操作",
      key: "option",
      width: 270,
      search: false,
      fixed: "right",
      render: (_, record) => (
        <Space className="table-inline-actions amis-project-table-actions" size={2} wrap={false}>
          <Button
            type="link"
            icon={<SettingOutlined />}
            loading={openingTarget === `editor-${record.id}`}
            disabled={!platformReachable || (Boolean(openingTarget) && openingTarget !== `editor-${record.id}`)}
            onClick={(event) => {
              event.stopPropagation();
              openAmisTab(record.id, "editor");
            }}
          >
            编辑
          </Button>
          <Button
            type="link"
            icon={<EyeOutlined />}
            loading={openingTarget === `preview-${record.id}`}
            disabled={!platformReachable || (Boolean(openingTarget) && openingTarget !== `preview-${record.id}`)}
            onClick={(event) => {
              event.stopPropagation();
              openAmisTab(record.id, "preview");
            }}
          >
            预览
          </Button>
          <Button
            type="link"
            icon={<RocketOutlined />}
            onClick={(event) => {
              event.stopPropagation();
              navigate(`/ide/publish?projectId=${record.id}`);
            }}
          >
            发布
          </Button>
          {mode === "editor" ? (
            <Dropdown
              trigger={["click"]}
              menu={{
                items: [
                  {
                    key: "reset",
                    label: "恢复默认页面",
                    icon: <RedoOutlined />,
                    danger: true,
                    disabled: !platformReachable,
                  },
                ],
                onClick: ({ domEvent }) => {
                  domEvent.stopPropagation();
                  confirmResetProject(record.id);
                },
              }}
            >
              <Button
                type="link"
                icon={<MoreOutlined />}
                loading={resetMutation.isPending && record.id === effectiveProjectId}
                onClick={(event) => {
                  event.stopPropagation();
                }}
              >
                更多
              </Button>
            </Dropdown>
          ) : null}
        </Space>
      ),
    },
  ];

  if (!platformReachable) {
    return (
      <Alert
        showIcon
        type="warning"
        message="平台服务暂不可达"
        description="低代码项目入口和已保存页面状态已暂停展示，服务恢复后会自动重新加载。"
      />
    );
  }

  if (projectsQuery.isLoading) {
    return <Skeleton active />;
  }

  if (projectsQuery.isError) {
    return (
      <Alert
        showIcon
        type="error"
        message="应用项目加载失败"
        description={getRequestErrorDescription(projectsQuery.error, "当前无法读取低代码项目入口")}
        action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
      />
    );
  }

  if (!effectiveProjectId) {
    return (
      <Empty
        description="当前还没有可绑定的应用项目"
        image={Empty.PRESENTED_IMAGE_SIMPLE}
      >
        <Space>
          <Button type="primary" onClick={() => navigate("/ide/projects/new")}>
            新建应用项目
          </Button>
          <Button onClick={() => navigate("/admin/apps/projects")}>打开应用项目管理</Button>
        </Space>
      </Empty>
    );
  }

  const pageActions = (
    <Space size={8} wrap>
      <Button icon={isEditorMode ? <EyeOutlined /> : <SettingOutlined />} onClick={() => navigate(`/ide/${switchMode}?projectId=${effectiveProjectId}`)}>
        {switchLabel}
      </Button>
      <Button icon={<CodeOutlined />} onClick={() => navigate(`/ide/code-editor?projectId=${effectiveProjectId}`)}>
        代码编辑器
      </Button>
      <Button icon={<RocketOutlined />} onClick={() => navigate(`/ide/publish?projectId=${effectiveProjectId}`)}>
        发布与分享
      </Button>
      <Button
        type="primary"
        icon={<ExportOutlined />}
        loading={openingTarget === `${mode}-${effectiveProjectId}`}
        disabled={!platformReachable || (Boolean(openingTarget) && openingTarget !== `${mode}-${effectiveProjectId}`)}
        onClick={() => openAmisTab(effectiveProjectId, mode)}
      >
        打开{getModeLabel(mode)}
      </Button>
      <Dropdown
        menu={{
          items: [
            ...(isEditorMode
              ? [{
                key: "reset",
                label: "恢复当前项目默认页面",
                icon: <RedoOutlined />,
                danger: true,
                disabled: !platformReachable,
              }]
              : []),
            {
              key: "manage",
              label: "打开应用项目管理",
            },
          ],
          onClick: ({ key }) => {
            if (key === "reset") {
              confirmResetProject(effectiveProjectId);
              return;
            }

            navigate("/admin/apps/projects");
          },
        }}
      >
        <Button icon={<MoreOutlined />}>更多</Button>
      </Dropdown>
    </Space>
  );

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      {projectPageQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="当前无法读取项目绑定的 Amis 页面"
          description={getRequestErrorDescription(projectPageQuery.error, "请确认当前工作空间与项目权限后重试")}
        />
      ) : null}

      <LowCodeWorkflowStatus
        current={isEditorMode ? "editor" : "preview"}
        projectPage={projectPageQuery.data}
        projectId={effectiveProjectId}
        loading={projectPageQuery.isLoading}
        extra={pageActions}
        showActions={false}
      />

      <ProCard title="项目入口">
        <ProTable<AppProjectItem>
          className="amis-project-table"
          actionRef={actionRef}
          rowKey="id"
          columns={columns}
          tableLayout="fixed"
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
          }}
          search={{
            labelWidth: "auto",
            defaultCollapsed: false,
            span: 8,
          }}
          options={false}
          scroll={{ x: 840 }}
          request={async (params) => {
            try {
              const response = await listProjects({
                page: params.current,
                pageSize: params.pageSize,
                keyword: params.name as string | undefined,
                status: params.status as string | undefined,
              });

              return {
                data: response.items,
                success: true,
                total: response.total,
              };
            } catch (error) {
              message.error(getRequestErrorDescription(error, "查询应用项目列表失败"));
              return {
                data: [],
                success: false,
                total: 0,
              };
            }
          }}
          rowClassName={(record) => (record.id === effectiveProjectId ? "ant-table-row-selected" : "")}
          onRow={(record) => ({
            onClick: () => selectProject(record.id),
            style: { cursor: "pointer" },
          })}
        />
      </ProCard>
    </Space>
  );
}
