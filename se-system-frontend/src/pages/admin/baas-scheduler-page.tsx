import {
  ClockCircleOutlined,
  PlayCircleOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import {
  ModalForm,
  ProCard,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { App, Button, Space, Tag } from "antd";
import { useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  createBaaSTask,
  deleteBaaSTask,
  listBaaSTasks,
  runBaaSTaskNow,
  updateBaaSTask,
} from "../../services/baas";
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
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<PaginationState>({
    current: 1,
    pageSize: 8,
  });
  const [createVisible, setCreateVisible] = useState(false);
  const [editingTask, setEditingTask] = useState<BaaSScheduledTaskItem | null>(null);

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
  });

  const createMutation = useMutation({
    mutationFn: (payload: BaaSScheduledTaskPayload) => createBaaSTask(payload),
    onSuccess: () => {
      message.success("创建定时任务成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: () => message.error("创建定时任务失败"),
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
    onError: () => message.error("保存定时任务失败"),
  });

  const deleteMutation = useMutation({
    mutationFn: (taskId: number) => deleteBaaSTask(taskId),
    onSuccess: () => {
      message.success("删除定时任务成功");
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: () => message.error("删除定时任务失败"),
  });

  const runMutation = useMutation({
    mutationFn: (taskId: number) => runBaaSTaskNow(taskId),
    onSuccess: () => {
      message.success("手动执行定时任务成功");
      void queryClient.invalidateQueries({ queryKey: ["baas-scheduler"] });
    },
    onError: () => message.error("手动执行定时任务失败"),
  });

  const summary = tasksQuery.data?.summary;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "任务总数", value: summary?.total_count ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "启用任务", value: summary?.active_count ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "暂停任务", value: summary?.paused_count ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "最小精度", value: `${summary?.minute_floor ?? 1} 分钟` }} />
      </div>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: "任务筛选", resetText: "重置条件" } }}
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
        </QueryFilter>
      </ProCard>

      <ProCard
        title="定时任务列表"
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateVisible(true)}>
            新建定时任务
          </Button>
        }
      >
        <ProTable<BaaSScheduledTaskItem>
          rowKey="id"
          search={false}
          options={false}
          dataSource={tasksQuery.data?.items ?? []}
          loading={tasksQuery.isLoading}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: tasksQuery.data?.total ?? 0,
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
              render: (_, record) => <HorizontalText value={record.last_result} maxWidth={160} />,
            },
            {
              title: "操作",
              key: "option",
              width: 220,
              fixed: "right",
              render: (_, record) => (
                <Space size={12}>
                  <Button
                    type="link"
                    icon={<PlayCircleOutlined />}
                    onClick={() => runMutation.mutate(record.id)}
                  >
                    立即执行
                  </Button>
                  <Button type="link" onClick={() => setEditingTask(record)}>
                    编辑
                  </Button>
                  <Button type="link" danger onClick={() => deleteMutation.mutate(record.id)}>
                    删除
                  </Button>
                </Space>
              ),
            },
          ]}
        />
      </ProCard>

      <ModalForm<BaaSScheduledTaskPayload>
        open={createVisible}
        title="新建定时任务"
        modalProps={{ destroyOnClose: true, onCancel: () => setCreateVisible(false) }}
        onFinish={async (values) => {
          await createMutation.mutateAsync({
            name: values.name,
            task_code: values.task_code,
            task_type: values.task_type,
            status: values.status,
            interval_minutes: values.interval_minutes,
            target_value: values.target_value,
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
          initialValue="device-control"
          rules={[{ required: true }]}
          valueEnum={{
            "device-control": "设备定时控制",
            "data-collect": "数据定时采集",
            "scene-trigger": "场景定时触发",
          }}
        />
        <ProFormSelect
          name="status"
          label="任务状态"
          initialValue="active"
          valueEnum={{
            active: "启用",
            paused: "暂停",
          }}
        />
        <ProFormDigit
          name="interval_minutes"
          label="执行间隔（分钟）"
          min={1}
          initialValue={5}
          rules={[{ required: true }]}
        />
        <ProFormText name="target_value" label="目标对象" />
        <ProFormTextArea name="action_summary" label="动作说明" />
      </ModalForm>

      <ModalForm<BaaSScheduledTaskPayload>
        open={Boolean(editingTask)}
        title="编辑定时任务"
        initialValues={editingTask ?? undefined}
        modalProps={{ destroyOnClose: true, onCancel: () => setEditingTask(null) }}
        onFinish={async (values) => {
          if (!editingTask) {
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
        <ProFormText name="target_value" label="目标对象" />
        <ProFormTextArea name="action_summary" label="动作说明" />
      </ModalForm>
    </Space>
  );
}
