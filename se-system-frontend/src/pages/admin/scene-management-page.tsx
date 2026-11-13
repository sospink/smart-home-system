import {
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  PlayCircleOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import {
  DrawerForm,
  ProCard,
  ProForm,
  ProFormList,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  App,
  Button,
  Descriptions,
  Drawer,
  Empty,
  Form,
  Popconfirm,
  Space,
  Tabs,
  Tag,
  Tooltip,
  Typography,
} from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription, getRequestErrorMessage } from "../../lib/request";
import { listDevices } from "../../services/devices";
import {
  createScene,
  deleteScene,
  executeScene,
  listSceneExecutions,
  listScenes,
  updateScene,
  type SceneAction,
  type SceneActionResult,
  type SceneExecutionItem,
  type SceneItem,
  type ScenePayload,
} from "../../services/scenes";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceItem } from "../../types/api";

interface SceneFilters {
  keyword: string;
  status: string;
  triggerType: string;
}

interface PaginationState {
  current: number;
  pageSize: number;
}

interface SceneActionRow extends SceneAction {
  row_key: string;
}

const initialFilters: SceneFilters = {
  keyword: "",
  status: "",
  triggerType: "",
};

const triggerTypeNames: Record<SceneItem["trigger_type"], string> = {
  manual: "手动触发",
  schedule: "定时触发",
  "device-event": "设备事件",
};

const commandNames: Record<SceneAction["command"], string> = {
  turn_on: "开启",
  turn_off: "关闭",
};

function formatDateTime(value?: string | null) {
  return value ? new Date(value).toLocaleString("zh-CN") : "-";
}

function deviceKey(device: DeviceItem) {
  return device.external_device_id || device.product_key;
}

function renderSceneStatus(status: SceneItem["status"]) {
  return status === "enabled" ? <Tag color="success">启用</Tag> : <Tag>停用</Tag>;
}

function renderExecutionStatus(status: SceneExecutionItem["result_status"] | SceneActionResult["status"]) {
  if (status === "success") {
    return <Tag color="success">成功</Tag>;
  }
  if (status === "failed") {
    return <Tag color="error">失败</Tag>;
  }
  return <Tag>待确认</Tag>;
}

// 合同第17条：场景管理需形成查询、配置、执行、回执与审计可追溯闭环。
export function SceneManagementPage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const canManageScenes = hasPermission(user, "device.manage") || hasPermission(user, "scene.manage");
  const canDeleteScenes = user?.role_code === "admin";
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 8 });
  const [executionPagination, setExecutionPagination] = useState<PaginationState>({ current: 1, pageSize: 6 });
  const [editorVisible, setEditorVisible] = useState(false);
  const [editingScene, setEditingScene] = useState<SceneItem | null>(null);
  const [detailSceneId, setDetailSceneId] = useState<number | null>(null);
  const [form] = Form.useForm<ScenePayload>();

  const scenesQuery = useQuery({
    queryKey: ["scenes", filters, pagination],
    queryFn: () =>
      listScenes({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        status: filters.status,
        triggerType: filters.triggerType,
      }),
    enabled: platformReachable,
  });

  const summaryQuery = useQuery({
    queryKey: ["scenes", "summary"],
    queryFn: () => listScenes({ page: 1, pageSize: 100 }),
    enabled: platformReachable,
  });

  const devicesQuery = useQuery({
    queryKey: ["scenes", "device-options"],
    queryFn: () => listDevices({ page: 1, pageSize: 100, sourceScope: "all" }),
    enabled: platformReachable,
  });

  const scenesUnavailable = !platformReachable || scenesQuery.isError;
  const summaryUnavailable = !platformReachable || summaryQuery.isError || !summaryQuery.data;
  const devicesUnavailable = !platformReachable || devicesQuery.isError || !devicesQuery.data;

  const detailScene = useMemo(
    () => scenesUnavailable || summaryUnavailable
      ? null
      : [...(scenesQuery.data?.items ?? []), ...(summaryQuery.data?.items ?? [])]
      .find((scene) => scene.id === detailSceneId) ?? null,
    [detailSceneId, scenesQuery.data?.items, scenesUnavailable, summaryQuery.data?.items, summaryUnavailable],
  );

  const executionsQuery = useQuery({
    queryKey: ["scene-executions", detailScene?.id, executionPagination],
    queryFn: () =>
      listSceneExecutions(detailScene!.id, {
        page: executionPagination.current,
        pageSize: executionPagination.pageSize,
      }),
    enabled: platformReachable && Boolean(detailScene),
  });

  const executionsUnavailable = !platformReachable || executionsQuery.isError;
  const sceneWriteActionsDisabled =
    !canManageScenes ||
    scenesUnavailable ||
    devicesUnavailable ||
    scenesQuery.isLoading ||
    devicesQuery.isLoading;
  const sceneDeleteActionsDisabled = !canDeleteScenes || scenesUnavailable || scenesQuery.isLoading;

  const controllableDevices = useMemo(
    () =>
      [...(devicesUnavailable ? [] : devicesQuery.data?.items ?? [])]
        .filter((device) => device.control_available)
        .sort((left, right) => {
		  const sourceOrder = Number(right.source_kind === "real") - Number(left.source_kind === "real");
          return sourceOrder || left.name.localeCompare(right.name, "zh-CN");
        }),
    [devicesQuery.data, devicesUnavailable],
  );

  const devicesByKey = useMemo(
    () => new Map((devicesUnavailable ? [] : devicesQuery.data?.items ?? []).map((device) => [deviceKey(device), device])),
    [devicesQuery.data, devicesUnavailable],
  );

  const createMutation = useMutation({
    mutationFn: (payload: ScenePayload) => createScene(payload),
    onSuccess: () => {
      message.success("创建场景成功");
      setEditorVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["scenes"] });
    },
    onError: (error) => message.error(getRequestErrorMessage(error, "创建场景失败")),
  });

  const updateMutation = useMutation({
    mutationFn: ({ sceneId, payload }: { sceneId: number; payload: ScenePayload }) => updateScene(sceneId, payload),
    onSuccess: () => {
      message.success("保存场景成功");
      setEditorVisible(false);
      setEditingScene(null);
      void queryClient.invalidateQueries({ queryKey: ["scenes"] });
    },
    onError: (error) => message.error(getRequestErrorMessage(error, "保存场景失败")),
  });

  const deleteMutation = useMutation({
    mutationFn: (sceneId: number) => deleteScene(sceneId),
    onSuccess: () => {
      message.success("删除场景成功");
      setDetailSceneId(null);
      void queryClient.invalidateQueries({ queryKey: ["scenes"] });
    },
    onError: (error) => message.error(getRequestErrorMessage(error, "删除场景失败")),
  });

  const executeMutation = useMutation({
    mutationFn: (sceneId: number) => executeScene(sceneId, user?.display_name ?? user?.username),
    onSuccess: (result) => {
      message.success(result.message);
      setDetailSceneId(result.scene.id);
      setExecutionPagination((current) => ({ ...current, current: 1 }));
      void queryClient.invalidateQueries({ queryKey: ["scenes"] });
      void queryClient.invalidateQueries({ queryKey: ["scene-executions", result.scene.id] });
      void queryClient.invalidateQueries({ queryKey: ["device-list"] });
    },
    onError: (error, sceneId) => {
      message.error(getRequestErrorMessage(error, "执行场景失败"));
      void queryClient.invalidateQueries({ queryKey: ["scenes"] });
      void queryClient.invalidateQueries({ queryKey: ["scene-executions", sceneId] });
    },
  });

  const allScenes = summaryUnavailable ? [] : summaryQuery.data.items;
  const enabledCount = allScenes.filter((scene) => scene.status === "enabled").length;
  const configuredCount = allScenes.filter((scene) => (scene.actions ?? []).length > 0).length;
  const executionCount = allScenes.reduce((total, scene) => total + scene.execute_count, 0);

  const openCreate = () => {
    setEditingScene(null);
    form.setFieldsValue({
      name: "",
      scene_code: "",
      status: "disabled",
      trigger_type: "manual",
      trigger_summary: "由用户在管理控制台手动触发",
      action_summary: "",
      device_scope: "",
      actions: [{ device_key: "", command: "turn_on" }],
      created_by: user?.display_name ?? user?.username,
    });
    setEditorVisible(true);
  };

  const openEdit = (scene: SceneItem) => {
    setEditingScene(scene);
    form.setFieldsValue({
      name: scene.name,
      scene_code: scene.scene_code,
      status: scene.status,
      trigger_type: scene.trigger_type,
      trigger_summary: scene.trigger_summary,
      action_summary: scene.action_summary,
      device_scope: scene.device_scope,
      actions: scene.actions ?? [{ device_key: "", command: "turn_on" }],
      created_by: user?.display_name ?? user?.username,
    });
    setEditorVisible(true);
  };

  const buildPayload = (values: ScenePayload): ScenePayload => {
    const actions = (values.actions ?? []).filter((action) => action.device_key && action.command);
    const deviceScope = actions
      .map((action) => devicesByKey.get(action.device_key)?.name ?? action.device_key)
      .join(" / ");

    return {
      ...values,
      actions,
      device_scope: deviceScope,
      created_by: user?.display_name ?? user?.username,
    };
  };

  const actionDescription = (scene: SceneItem) => {
    const actions = scene.actions ?? [];
    return `将下发 ${actions.length} 个真实设备动作。`;
  };

  const sceneActionsAreExecutable = (scene: SceneItem) => {
    const actions = scene.actions ?? [];
    return actions.length > 0 && actions.every((action) => devicesByKey.get(action.device_key)?.control_available);
  };

  const renderActionResult = (result: SceneActionResult) => {
    const device = devicesByKey.get(result.device_key);
    return (
      <Tooltip key={`${result.device_key}-${result.command}`} title={result.message}>
        <Tag color={result.status === "success" ? "success" : "error"}>
          {device?.name ?? result.device_key} · {commandNames[result.command]} · {result.status === "success" ? "成功" : "失败"}
        </Tag>
      </Tooltip>
    );
  };

  const sceneActionTable = (scene: SceneItem) => (
    <ProTable<SceneActionRow>
      rowKey="row_key"
      search={false}
      options={false}
      pagination={false}
      dataSource={(scene.actions ?? []).map((action, index) => ({
        ...action,
        row_key: `${action.device_key}-${action.command}-${index}`,
      }))}
      locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="尚未配置可执行设备动作" /> }}
      columns={[
        {
          title: "目标设备",
          dataIndex: "device_key",
          width: 260,
          render: (_, action) => {
            const device = devicesByKey.get(action.device_key);
            return (
              <Space size={6}>
                <Typography.Text>{device?.name ?? action.device_key}</Typography.Text>
				<Tag color={device?.source_kind === "real" ? "success" : "default"}>
				  {device?.source_kind === "real" ? "真实接入" : "平台样例"}
                </Tag>
              </Space>
            );
          },
        },
        {
          title: "控制动作",
          dataIndex: "command",
          width: 120,
          render: (_, action) => <Tag color={action.command === "turn_on" ? "blue" : "default"}>{commandNames[action.command]}</Tag>,
        },
        {
          title: "设备标识",
          dataIndex: "device_key",
          render: (value) => <HorizontalText value={String(value)} copyable maxWidth={360} />,
        },
      ]}
    />
  );

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "场景总数", value: summaryUnavailable ? "-" : summaryQuery.data.total, suffix: "个" }} />
        <StatisticCard statistic={{ title: "启用场景", value: summaryUnavailable ? "-" : enabledCount, suffix: "个" }} />
        <StatisticCard statistic={{ title: "已配置动作", value: summaryUnavailable ? "-" : configuredCount, suffix: "个" }} />
        <StatisticCard statistic={{ title: "累计执行", value: summaryUnavailable ? "-" : executionCount, suffix: "次" }} />
      </div>

      <StandardFilterCard<SceneFilters>
        title="场景筛选"
        initialValues={initialFilters}
        onFinish={async (values) => {
          setFilters({
            keyword: values.keyword ?? "",
            status: values.status ?? "",
            triggerType: values.triggerType ?? "",
          });
          setPagination((current) => ({ ...current, current: 1 }));
          return true;
        }}
      >
        <ProFormText name="keyword" label="关键字" placeholder="场景名称 / 编码 / 动作" />
        <ProFormSelect
          name="status"
          label="场景状态"
          options={[
            { label: "启用", value: "enabled" },
            { label: "停用", value: "disabled" },
          ]}
        />
        <ProFormSelect
          name="triggerType"
          label="触发方式"
          options={Object.entries(triggerTypeNames).map(([value, label]) => ({ value, label }))}
        />
      </StandardFilterCard>

      <ProCard>
        {scenesQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="场景列表加载失败"
            description={getRequestErrorDescription(scenesQuery.error, "当前工作空间的场景暂时不可用。")}
            action={<Button size="small" onClick={() => void scenesQuery.refetch()}>重新加载</Button>}
            style={{ marginBottom: 16 }}
          />
        ) : null}
        {devicesQuery.isError ? (
          <Alert
            showIcon
            type="warning"
            message="设备选项加载失败"
            description={getRequestErrorDescription(devicesQuery.error, "暂时无法配置场景动作，请稍后重试。")}
            action={<Button size="small" onClick={() => void devicesQuery.refetch()}>重新加载</Button>}
            style={{ marginBottom: 16 }}
          />
        ) : null}

        <ProTable<SceneItem>
          rowKey="id"
          headerTitle="场景列表"
          search={false}
          options={false}
          loading={scenesQuery.isLoading}
          dataSource={scenesUnavailable ? [] : scenesQuery.data?.items ?? []}
          toolBarRender={() => [
            <Button key="create-scene" type="primary" icon={<PlusOutlined />} disabled={sceneWriteActionsDisabled} onClick={openCreate}>
              新建场景
            </Button>,
          ]}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: scenesUnavailable ? 0 : scenesQuery.data?.total ?? 0,
            position: ["bottomRight"],
            onChange: (current, pageSize) => setPagination({ current, pageSize }),
          }}
          scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
          locale={{
            emptyText: scenesUnavailable
              ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
              : scenesQuery.isLoading
                ? "场景加载中"
                : <Empty description="当前工作空间暂无场景" />,
          }}
          columns={[
            {
              title: "场景名称",
              dataIndex: "name",
              width: 180,
              render: (_, scene) => <HorizontalText value={scene.name} strong maxWidth={160} />,
            },
            {
              title: "场景编码",
              dataIndex: "scene_code",
              width: 180,
              render: (_, scene) => <HorizontalText value={scene.scene_code} copyable maxWidth={160} />,
            },
            {
              title: "状态",
              dataIndex: "status",
              width: 90,
              render: (_, scene) => renderSceneStatus(scene.status),
            },
            {
              title: "触发方式",
              dataIndex: "trigger_type",
              width: 110,
              render: (_, scene) => triggerTypeNames[scene.trigger_type],
            },
            {
              title: "动作配置",
              dataIndex: "actions",
              width: 130,
              render: (_, scene) => {
                const actionCount = scene.actions?.length ?? 0;
                return actionCount > 0 ? (
                  <Tag color="processing">{actionCount} 个设备动作</Tag>
                ) : (
                  <Tag color="warning">待配置</Tag>
                );
              },
            },
            {
              title: "最近结果",
              dataIndex: "last_result",
              width: 280,
              render: (_, scene) => <HorizontalText value={scene.last_result || "尚无执行记录"} maxWidth={250} />,
            },
            {
              title: "累计执行",
              dataIndex: "execute_count",
              width: 100,
              render: (_, scene) => `${scene.execute_count} 次`,
            },
            {
              title: "最近执行",
              dataIndex: "last_executed_at",
              width: 180,
              render: (_, scene) => formatDateTime(scene.last_executed_at),
            },
            {
              title: "操作",
              key: "actions",
              width: 300,
              fixed: "right",
              render: (_, scene) => {
                const actionsExecutable = sceneActionsAreExecutable(scene);
                const executable = scene.status === "enabled" && actionsExecutable && !sceneWriteActionsDisabled;
                const executionHint = !platformReachable
                  ? "平台服务暂不可达，当前无法执行场景"
                  : devicesUnavailable
                    ? "设备状态尚未加载完成"
                    : scene.status !== "enabled"
                      ? "请先启用场景"
                      : actionsExecutable
                        ? undefined
                        : "场景目标当前不可执行，请先编辑场景";
                return (
                  <Space size={4}>
                    <Button
                      type="link"
                      icon={<EyeOutlined />}
                      onClick={() => {
                        setDetailSceneId(scene.id);
                        setExecutionPagination((current) => ({ ...current, current: 1 }));
                      }}
                    >
                      详情
                    </Button>
                    <Button type="link" icon={<EditOutlined />} disabled={sceneWriteActionsDisabled} onClick={() => openEdit(scene)}>
                      编辑
                    </Button>
                    <Popconfirm
                      title={`确认执行“${scene.name}”吗？`}
                      description={executable ? actionDescription(scene) : executionHint}
                      okText="确认执行"
                      cancelText="取消"
                      disabled={!executable}
                      onConfirm={() => {
                        setDetailSceneId(scene.id);
                        executeMutation.mutate(scene.id);
                      }}
                    >
                      <Tooltip title={executionHint}>
                        <Button
                          type="link"
                          icon={<PlayCircleOutlined />}
                          disabled={!executable}
                          loading={executeMutation.isPending && executeMutation.variables === scene.id}
                        >
                          执行
                        </Button>
                      </Tooltip>
                    </Popconfirm>
                    <Popconfirm
                      title="确定删除该场景吗？"
                      description="执行记录会保留用于审计追溯。"
                      okText="删除"
                      cancelText="取消"
                      okButtonProps={{ danger: true }}
                      disabled={sceneDeleteActionsDisabled}
                      onConfirm={() => deleteMutation.mutate(scene.id)}
                    >
                      <Button type="link" danger icon={<DeleteOutlined />} disabled={sceneDeleteActionsDisabled}>
                        删除
                      </Button>
                    </Popconfirm>
                  </Space>
                );
              },
            },
          ]}
        />
      </ProCard>

      <Drawer
        open={Boolean(detailSceneId)}
        width={920}
        title={detailScene ? `场景详情｜${detailScene.name}` : "场景详情"}
        destroyOnHidden
        onClose={() => setDetailSceneId(null)}
        extra={
          detailScene ? (
            <Button icon={<EditOutlined />} disabled={sceneWriteActionsDisabled} onClick={() => openEdit(detailScene)}>
              编辑场景
            </Button>
          ) : null
        }
      >
        {scenesUnavailable ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="平台服务暂不可达，场景详情已隐藏" />
        ) : detailScene ? (
          <Tabs
            items={[
              {
                key: "definition",
                label: "场景配置",
                children: (
                  <Space direction="vertical" size={16} style={{ width: "100%" }}>
                    <Descriptions
                      bordered
                      size="small"
                      column={2}
                      items={[
                        { key: "code", label: "场景编码", children: <Typography.Text copyable>{detailScene.scene_code}</Typography.Text> },
                        { key: "status", label: "场景状态", children: renderSceneStatus(detailScene.status) },
                        { key: "trigger", label: "触发方式", children: triggerTypeNames[detailScene.trigger_type] },
                        { key: "count", label: "累计执行", children: `${detailScene.execute_count} 次` },
                        { key: "trigger-summary", label: "触发说明", children: detailScene.trigger_summary || "-", span: 2 },
                        { key: "action-summary", label: "动作说明", children: detailScene.action_summary || "-", span: 2 },
                        { key: "last", label: "最近结果", children: detailScene.last_result || "尚无执行记录", span: 2 },
                      ]}
                    />
                    {sceneActionTable(detailScene)}
                  </Space>
                ),
              },
              {
                key: "executions",
                label: `执行记录（${executionsUnavailable ? "-" : executionsQuery.data?.total ?? detailScene.execute_count}）`,
                children: executionsQuery.isError ? (
                  <Alert
                    showIcon
                    type="error"
                    message="执行记录加载失败"
                    description={getRequestErrorDescription(executionsQuery.error, "暂时无法查看场景执行记录。")}
                  />
                ) : (
                  <ProTable<SceneExecutionItem>
                    rowKey="id"
                    search={false}
                    options={false}
                    loading={executionsQuery.isLoading}
                    dataSource={executionsUnavailable ? [] : executionsQuery.data?.items ?? []}
                    scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
                    pagination={{
                      current: executionPagination.current,
                      pageSize: executionPagination.pageSize,
                      total: executionsUnavailable ? 0 : executionsQuery.data?.total ?? 0,
                      position: ["bottomRight"],
                      onChange: (current, pageSize) => setExecutionPagination({ current, pageSize }),
                    }}
                    locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="尚无场景执行记录" /> }}
                    columns={[
                      {
                        title: "执行时间",
                        dataIndex: "created_at",
                        width: 180,
                        render: (_, execution) => formatDateTime(execution.created_at),
                      },
                      {
                        title: "结果",
                        dataIndex: "result_status",
                        width: 90,
                        render: (_, execution) => renderExecutionStatus(execution.result_status),
                      },
                      {
                        title: "执行人",
                        dataIndex: "executed_by",
                        width: 130,
                        render: (value) => value || "系统调度",
                      },
                      {
                        title: "耗时",
                        dataIndex: "duration_ms",
                        width: 90,
                        render: (_, execution) => `${execution.duration_ms} ms`,
                      },
                      {
                        title: "动作回执",
                        dataIndex: "action_results",
                        width: 380,
                        render: (_, execution) => {
                          const actionResults = execution.action_results ?? [];
                          return (
                            <Space size={[4, 4]} wrap>
                              {actionResults.length > 0
                                ? actionResults.map(renderActionResult)
                                : <Typography.Text type="secondary">无动作回执</Typography.Text>}
                            </Space>
                          );
                        },
                      },
                      {
                        title: "结果说明",
                        dataIndex: "result_message",
                        width: 300,
                        render: (_, execution) => <HorizontalText value={execution.result_message} maxWidth={280} />,
                      },
                    ]}
                  />
                ),
              },
            ]}
          />
        ) : null}
      </Drawer>

      <DrawerForm<ScenePayload>
        title={editingScene ? "编辑场景" : "新建场景"}
        open={editorVisible}
        width={820}
        form={form}
        submitter={{
          searchConfig: {
            submitText: editingScene ? "保存场景" : "创建场景",
            resetText: "取消",
          },
          submitButtonProps: {
            loading: createMutation.isPending || updateMutation.isPending,
            disabled: sceneWriteActionsDisabled,
          },
          resetButtonProps: {
            onClick: () => {
              setEditorVisible(false);
              setEditingScene(null);
            },
          },
        }}
        drawerProps={{
          destroyOnHidden: true,
          onClose: () => {
            setEditorVisible(false);
            setEditingScene(null);
          },
        }}
        onFinish={async (values) => {
          if (!platformReachable) {
            message.warning("平台服务暂不可达，当前无法保存场景");
            return false;
          }
          const payload = buildPayload(values);
          if (editingScene) {
            await updateMutation.mutateAsync({ sceneId: editingScene.id, payload });
          } else {
            await createMutation.mutateAsync(payload);
          }
          return true;
        }}
      >
        <ProForm.Group>
          <ProFormText name="name" label="场景名称" width="md" rules={[{ required: true, message: "请输入场景名称" }]} />
          <ProFormText
            name="scene_code"
            label="场景编码"
            width="md"
            disabled={Boolean(editingScene)}
            rules={[
              { required: true, message: "请输入场景编码" },
              { pattern: /^[a-z][a-z0-9-]*$/, message: "请使用小写字母、数字和短横线，并以字母开头" },
            ]}
          />
        </ProForm.Group>
        <ProForm.Group>
          <ProFormSelect
            name="status"
            label="场景状态"
            width="sm"
            options={[
              { label: "启用", value: "enabled" },
              { label: "停用", value: "disabled" },
            ]}
            rules={[{ required: true, message: "请选择场景状态" }]}
          />
          <ProFormSelect
            name="trigger_type"
            label="触发方式"
            width="sm"
            options={Object.entries(triggerTypeNames).map(([value, label]) => ({ value, label }))}
            rules={[{ required: true, message: "请选择触发方式" }]}
          />
        </ProForm.Group>
        <ProFormTextArea name="trigger_summary" label="触发说明" fieldProps={{ rows: 2, maxLength: 200, showCount: true }} />
        <ProFormTextArea
          name="action_summary"
          label="动作说明"
          rules={[{ required: true, message: "请填写动作说明" }]}
          fieldProps={{ rows: 2, maxLength: 300, showCount: true }}
        />
        <ProFormList<SceneAction>
          name="actions"
          label="设备动作"
          required
          isValidateList
          emptyListMessage="请至少配置一个设备动作"
          creatorButtonProps={{ creatorButtonText: "添加设备动作" }}
          copyIconProps={false}
          min={1}
        >
          <ProForm.Group>
            <ProFormSelect
              name="device_key"
              label="目标设备"
              width="lg"
              rules={[{ required: true, message: "请选择目标设备" }]}
              fieldProps={{
                loading: devicesQuery.isLoading,
                showSearch: true,
                optionFilterProp: "label",
                notFoundContent: devicesQuery.isLoading ? "设备加载中" : "暂无真实可执行设备",
              }}
              options={controllableDevices.map((device) => ({
                value: deviceKey(device),
                label: `${device.name}（真实接入）`,
              }))}
            />
            <ProFormSelect
              name="command"
              label="控制动作"
              width="sm"
              rules={[{ required: true, message: "请选择控制动作" }]}
              options={Object.entries(commandNames).map(([value, label]) => ({ value, label }))}
            />
          </ProForm.Group>
        </ProFormList>
        <ProFormText name="device_scope" hidden />
        <ProFormText name="created_by" hidden />
      </DrawerForm>
    </Space>
  );
}
