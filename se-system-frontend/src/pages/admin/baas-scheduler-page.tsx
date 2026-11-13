import {
  ClockCircleOutlined,
  PlayCircleOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import {
  ModalForm,
  ProCard,
  ProFormDependency,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Form, Popconfirm, Space, Tag, Tooltip } from "antd";
import { useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import {
  createBaaSTask,
  deleteBaaSTask,
  listBaaSTasks,
  runBaaSTaskNow,
  updateBaaSTask,
} from "../../services/baas";
import { listDataCollectionRules } from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { listScenes } from "../../services/scenes";
import { useAuthStore } from "../../stores/auth-store";
import type {
  BaaSScheduledTaskItem,
  BaaSScheduledTaskPayload,
} from "../../types/api";

interface Filters {
  keyword: string;
  taskType: string;
  status: string;
}

interface PaginationState {
  current: number;
  pageSize: number;
}

const initialFilters: Filters = {
  keyword: "",
  taskType: "",
  status: "",
};

function formatDateTime(value?: string | null) {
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

function renderTaskType(type: BaaSScheduledTaskItem["task_type"]) {
  switch (type) {
    case "device-control":
      return <Tag color="blue">设备定时控制</Tag>;
    case "data-collect":
      return <Tag color="green">数据定时采集</Tag>;
    case "scene-trigger":
      return <Tag color="orange">场景定时触发</Tag>;
    default:
      return <Tag>{type}</Tag>;
  }
}

// 合同第14条：定时任务管理页需支持分钟级任务配置、状态查看和手动触发闭环。
export function BaaSSchedulerPage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const canManageBaaS = hasPermission(currentUser, "baas.manage");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<PaginationState>({
    current: 1,
    pageSize: 8,
  });
  const [createVisible, setCreateVisible] = useState(false);
  const [editingTask, setEditingTask] = useState<BaaSScheduledTaskItem | null>(null);
  const [createForm] = Form.useForm<BaaSScheduledTaskPayload>();
  const [editForm] = Form.useForm<BaaSScheduledTaskPayload>();

  const tasksQuery = useQuery({
    queryKey: ["baas-scheduler", filters, pagination],
    queryFn: () =>
      listBaaSTasks({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        taskType: filters.taskType,
        status: filters.status,
      }),
    enabled: connectivity.browserOnline && connectivity.backendReachable,
  });

  const targetQueries = useQuery({
    queryKey: ["baas-scheduler", "target-options"],
    enabled: canManageBaaS && connectivity.browserOnline && connectivity.backendReachable,
    queryFn: async () => {
      const [devices, rules, scenes] = await Promise.all([
        listDevices({ page: 1, pageSize: 100 }),
        listDataCollectionRules({ page: 1, pageSize: 100, status: "active" }),
        listScenes({ page: 1, pageSize: 100, status: "enabled" }),
      ]);
      return { devices: devices.items, rules: rules.items, scenes: scenes.items };
    },
  });

  const createMutation = useMutation({
    mutationFn: (payload: BaaSScheduledTaskPayload) => createBaaSTask(payload),
    onSuccess: () => {
      message.success("创建定时任务成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "创建定时任务失败")),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      taskId,
      payload,
    }: {
      taskId: number;
      payload: BaaSScheduledTaskPayload;
    }) => updateBaaSTask(taskId, payload),
    onSuccess: () => {
      message.success("保存定时任务成功");
      setEditingTask(null);
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "保存定时任务失败")),
  });

  const deleteMutation = useMutation({
    mutationFn: (taskId: number) => deleteBaaSTask(taskId),
    onSuccess: () => {
      message.success("删除定时任务成功");
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "删除定时任务失败")),
  });

  const runMutation = useMutation({
    mutationFn: (taskId: number) => runBaaSTaskNow(taskId),
    onSuccess: (task) => {
      message.success(task.last_result || `定时任务执行成功，运行次数 ${task.run_count}`);
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "手动执行定时任务失败")),
  });

  const summary = tasksQuery.data?.summary;
  const tasksUnavailable =
    !connectivity.browserOnline ||
    !connectivity.backendReachable ||
    tasksQuery.isError;
  const taskSummary = tasksUnavailable ? undefined : summary;
  const taskWriteActionsDisabled =
    !canManageBaaS ||
    tasksUnavailable ||
    tasksQuery.isLoading ||
    !tasksQuery.data ||
    targetQueries.isError ||
    targetQueries.isLoading ||
    !targetQueries.data;
  const taskRunBlockReason = (task: BaaSScheduledTaskItem) => {
    if (tasksUnavailable) {
      return "平台服务暂不可达，当前无法执行任务";
    }
    if (targetQueries.isLoading || targetQueries.isError || !targetQueries.data) {
      return "任务目标尚未加载完成";
    }
    if (task.task_type !== "device-control") {
      return undefined;
    }
    const targetDevice = targetQueries.data?.devices.find(
      (device) => (device.external_device_id || device.product_key) === task.target_value,
    );
    return targetDevice?.control_available ? undefined : "目标设备当前不可执行，请先编辑任务";
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "任务总数", value: taskSummary?.total_count ?? "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "启用任务", value: taskSummary?.active_count ?? "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "暂停任务", value: taskSummary?.paused_count ?? "-", suffix: "个" }} />
        <StatisticCard statistic={{ title: "最小精度", value: taskSummary ? `${taskSummary.minute_floor} 分钟` : "-" }} />
      </div>

      {tasksQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="定时任务列表加载失败"
          description={getRequestErrorDescription(tasksQuery.error, "当前无法获取定时任务列表，请稍后重试。")}
          action={<Button size="small" onClick={() => void tasksQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {canManageBaaS && targetQueries.isError ? (
        <Alert
          showIcon
          type="error"
          message="任务目标加载失败"
          description={getRequestErrorDescription(targetQueries.error, "当前无法获取设备、采集规则或场景，请稍后重试。")}
          action={<Button size="small" onClick={() => void targetQueries.refetch()}>重新加载</Button>}
        />
      ) : null}

      {!canManageBaaS ? (
        <Alert
          showIcon
          type="info"
          message="当前为只读访问"
          description="当前账号可查看定时任务及执行结果；新建、编辑、删除和立即执行需要 BaaS 管理权限。"
        />
      ) : null}

      <StandardFilterCard
        title="任务筛选"
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              taskType: values.taskType ?? "",
              status: values.status ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
        }}
      >
          <ProFormText name="keyword" label="关键字" placeholder="任务名称 / 编码 / 目标对象" />
          <ProFormSelect
            name="taskType"
            label="任务类型"
            valueEnum={{
              "device-control": "设备定时控制",
              "data-collect": "数据定时采集",
              "scene-trigger": "场景定时触发",
            }}
            fieldProps={{ allowClear: true }}
          />
          <ProFormSelect
            name="status"
            label="任务状态"
            valueEnum={{
              active: "启用",
              paused: "暂停",
            }}
            fieldProps={{ allowClear: true }}
          />
      </StandardFilterCard>

      <ProCard
        title="定时任务列表"
        extra={
          <Button type="primary" icon={<PlusOutlined />} disabled={taskWriteActionsDisabled} onClick={() => setCreateVisible(true)}>
            新建定时任务
          </Button>
        }
      >
        <ProTable<BaaSScheduledTaskItem>
          rowKey="id"
          search={false}
          options={false}
          dataSource={tasksUnavailable ? [] : tasksQuery.data?.items ?? []}
          loading={tasksQuery.isLoading}
          locale={{
            emptyText: tasksUnavailable
                ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
                : tasksQuery.isLoading
                  ? "定时任务加载中"
                : <Empty description="当前工作空间暂无定时任务" />,
          }}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: tasksUnavailable ? 0 : tasksQuery.data?.total ?? 0,
            position: ["bottomRight"],
            onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
          }}
          scroll={{ x: "max-content" }}
          columns={[
            {
              title: "任务名称",
              dataIndex: "name",
              width: 200,
              render: (_, record) => <HorizontalText value={record.name} strong maxWidth={180} />,
            },
            {
              title: "任务类型",
              dataIndex: "task_type",
              width: 150,
              render: (_, record) => renderTaskType(record.task_type),
            },
            {
              title: "调度规则",
              dataIndex: "interval_minutes",
              width: 120,
              render: (_, record) => (
                <Space size={6}>
                  <ClockCircleOutlined />
                  <span>每 {record.interval_minutes} 分钟</span>
                </Space>
              ),
            },
            {
              title: "目标对象",
              dataIndex: "target_value",
              width: 160,
              render: (_, record) => <HorizontalText value={record.target_value} maxWidth={140} />,
            },
            {
              title: "动作说明",
              dataIndex: "action_summary",
              width: 260,
              render: (_, record) => <HorizontalText value={record.action_summary} maxWidth={240} />,
            },
            {
              title: "状态",
              dataIndex: "status",
              width: 100,
              render: (_, record) => (
                <Tag color={record.status === "active" ? "green" : "default"}>
                  {record.status === "active" ? "启用" : "暂停"}
                </Tag>
              ),
            },
            {
              title: "下次执行",
              dataIndex: "next_run_at",
              width: 160,
              render: (_, record) => formatDateTime(record.next_run_at),
            },
            {
              title: "最近结果",
              dataIndex: "last_result",
              width: 180,
              render: (_, record) => (
                <Space size={6}>
                  <Tag color={record.last_status === "success" ? "success" : record.last_status === "failed" ? "error" : "default"}>
                    {record.last_status === "success" ? "成功" : record.last_status === "failed" ? "失败" : "未执行"}
                  </Tag>
                  <HorizontalText value={record.last_result || "等待首次执行"} maxWidth={160} />
                </Space>
              ),
            },
            {
              title: "操作",
              key: "option",
              width: 220,
              fixed: "right",
              render: (_, record) => {
                const runBlockReason = taskRunBlockReason(record);
                const canRun = !taskWriteActionsDisabled && !runBlockReason;
                return (
                  <Space size={12}>
                  <Popconfirm
                    disabled={!canRun}
                    title="确认立即执行该任务？"
                    description="任务将执行当前配置动作并记录结果。"
                    okText="确认执行"
                    cancelText="取消"
                    onConfirm={() => runMutation.mutate(record.id)}
                  >
                    <Tooltip title={runBlockReason}>
                      <Button
                        type="link"
                        icon={<PlayCircleOutlined />}
                        disabled={!canRun}
                        loading={runMutation.isPending}
                      >
                        立即执行
                      </Button>
                    </Tooltip>
                  </Popconfirm>
                  <Button type="link" disabled={taskWriteActionsDisabled} onClick={() => setEditingTask(record)}>
                    编辑
                  </Button>
                  <Button type="link" danger disabled={taskWriteActionsDisabled} onClick={() => deleteMutation.mutate(record.id)}>
                    删除
                  </Button>
                  </Space>
                );
              },
            },
          ]}
        />
      </ProCard>

      <ModalForm<BaaSScheduledTaskPayload>
        form={createForm}
        open={canManageBaaS && createVisible}
        title="新建定时任务"
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateVisible(false) }}
        submitter={{
          submitButtonProps: {
            disabled: taskWriteActionsDisabled,
            loading: createMutation.isPending,
          },
        }}
        initialValues={{ task_type: "device-control", status: "paused", interval_minutes: 5 }}
        onFinish={async (values) => {
          if (taskWriteActionsDisabled) {
            message.warning("平台服务暂不可达或任务目标未就绪，当前无法创建任务");
            return false;
          }
          await createMutation.mutateAsync({
            name: values.name,
            task_code: values.task_code,
            task_type: values.task_type,
            status: values.status,
            interval_minutes: values.interval_minutes,
            target_value: values.target_value,
            action_value: values.action_value,
            action_summary: values.action_summary,
            created_by: currentUser?.display_name ?? currentUser?.username ?? "系统管理员",
          });
          return true;
        }}
      >
        <ProFormText name="name" label="任务名称" rules={[{ required: true }]} />
        <ProFormText name="task_code" label="任务编码" />
        <ProFormSelect
          name="task_type"
          label="任务类型"
          rules={[{ required: true }]}
          valueEnum={{
            "device-control": "设备定时控制",
            "data-collect": "数据定时采集",
            "scene-trigger": "场景定时触发",
          }}
          fieldProps={{
            onChange: () => createForm.setFieldsValue({ target_value: undefined, action_value: undefined }),
          }}
        />
        <ProFormSelect
          name="status"
          label="任务状态"
          valueEnum={{
            active: "启用",
            paused: "暂停",
          }}
        />
        <ProFormDigit
          name="interval_minutes"
          label="执行间隔（分钟）"
          min={1}
          rules={[{ required: true }]}
        />
        <SchedulerTargetFields targetOptions={targetQueries.data} loading={targetQueries.isLoading} />
        <ProFormTextArea name="action_summary" label="动作说明" />
      </ModalForm>

      <ModalForm<BaaSScheduledTaskPayload>
        form={editForm}
        open={canManageBaaS && Boolean(editingTask)}
        title="编辑定时任务"
        initialValues={editingTask ?? undefined}
        modalProps={{ destroyOnHidden: true, onCancel: () => setEditingTask(null) }}
        submitter={{
          submitButtonProps: {
            disabled: taskWriteActionsDisabled,
            loading: updateMutation.isPending,
          },
        }}
        onFinish={async (values) => {
          if (!editingTask || taskWriteActionsDisabled) {
            if (taskWriteActionsDisabled) {
              message.warning("平台服务暂不可达或任务目标未就绪，当前无法保存任务");
            }
            return false;
          }
          await updateMutation.mutateAsync({
            taskId: editingTask.id,
            payload: {
              name: values.name,
              task_code: values.task_code,
              task_type: values.task_type,
              status: values.status,
              interval_minutes: values.interval_minutes,
              target_value: values.target_value,
              action_value: values.action_value,
              action_summary: values.action_summary,
              created_by: values.created_by,
            },
          });
          return true;
        }}
      >
        <ProFormText name="name" label="任务名称" rules={[{ required: true }]} />
        <ProFormText name="task_code" label="任务编码" />
        <ProFormSelect
          name="task_type"
          label="任务类型"
          rules={[{ required: true }]}
          valueEnum={{
            "device-control": "设备定时控制",
            "data-collect": "数据定时采集",
            "scene-trigger": "场景定时触发",
          }}
          fieldProps={{
            onChange: () => editForm.setFieldsValue({ target_value: undefined, action_value: undefined }),
          }}
        />
        <ProFormSelect
          name="status"
          label="任务状态"
          valueEnum={{
            active: "启用",
            paused: "暂停",
          }}
        />
        <ProFormDigit name="interval_minutes" label="执行间隔（分钟）" min={1} rules={[{ required: true }]} />
        <SchedulerTargetFields targetOptions={targetQueries.data} loading={targetQueries.isLoading} />
        <ProFormTextArea name="action_summary" label="动作说明" />
      </ModalForm>
    </Space>
  );
}

interface SchedulerTargetOptions {
  devices: Awaited<ReturnType<typeof listDevices>>["items"];
  rules: Awaited<ReturnType<typeof listDataCollectionRules>>["items"];
  scenes: Awaited<ReturnType<typeof listScenes>>["items"];
}

function SchedulerTargetFields({ targetOptions, loading }: { targetOptions?: SchedulerTargetOptions; loading?: boolean }) {
  return (
    <ProFormDependency name={["task_type"]}>
      {({ task_type: taskType }) => {
        if (taskType === "data-collect") {
          return (
            <ProFormSelect
              name="target_value"
              label="数据采集规则"
              rules={[{ required: true }]}
              fieldProps={{ loading }}
              options={(targetOptions?.rules ?? []).map((rule) => ({ label: rule.name, value: rule.rule_code }))}
            />
          );
        }
        if (taskType === "scene-trigger") {
          return (
            <ProFormSelect
              name="target_value"
              label="智慧家居场景"
              rules={[{ required: true }]}
              fieldProps={{ loading }}
              options={(targetOptions?.scenes ?? []).map((scene) => ({ label: scene.name, value: scene.scene_code }))}
            />
          );
        }
        return (
          <>
            <ProFormSelect
              name="target_value"
              label="控制设备"
              rules={[{ required: true }]}
              fieldProps={{ loading, notFoundContent: loading ? "设备加载中" : "暂无真实可执行设备" }}
              options={[...(targetOptions?.devices ?? [])]
                .filter((device) => device.control_available)
                .sort((left, right) => left.name.localeCompare(right.name, "zh-CN"))
                .map((device) => ({
                  label: `${device.name}（真实接入）`,
                  value: device.external_device_id || device.product_key,
                }))}
            />
            <ProFormSelect
              name="action_value"
              label="控制动作"
              rules={[{ required: true }]}
              options={[
                { label: "开启", value: "turn_on" },
                { label: "关闭", value: "turn_off" },
              ]}
            />
          </>
        );
      }}
    </ProFormDependency>
  );
}
