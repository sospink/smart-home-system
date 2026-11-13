import { DeleteOutlined, PlayCircleOutlined, PlusOutlined } from "@ant-design/icons";
import {
  ModalForm,
  ProCard,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Popconfirm, Space, Tag, Typography } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorMessage } from "../../lib/request";
import {
  createDataCollectionRule,
  deleteDataCollectionRule,
  listDataCollectionLogs,
  listDataCollectionRules,
  runDataCollectionRule,
  updateDataCollectionRule,
} from "../../services/data-services";
import { listDevices } from "../../services/devices";
import { listTenants } from "../../services/tenants";
import { useAuthStore } from "../../stores/auth-store";
import type {
  DataCollectionRuleItem,
  DataCollectionRulePayload,
  DeviceItem,
  TenantItem,
} from "../../types/api";

interface CollectionFilters {
  keyword: string;
  status: string;
  sourceType: string;
  sourceScope: "real" | "sample" | "all";
}

interface PaginationState {
  current: number;
  pageSize: number;
}

const initialFilters: CollectionFilters = {
  keyword: "",
  status: "",
  sourceType: "",
  sourceScope: "real",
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
    second: "2-digit",
  }).format(new Date(value));
}

function renderSourceType(sourceType: string) {
  const colorMap: Record<string, string> = {
    status: "blue",
    sensor: "green",
    operation: "purple",
  };

  const nameMap: Record<string, string> = {
    status: "状态数据",
    sensor: "传感器数据",
    operation: "操作日志",
  };

  return <Tag color={colorMap[sourceType] ?? "default"}>{nameMap[sourceType] ?? sourceType}</Tag>;
}

// 合同第47条：数据采集页需支持规则配置、实时日志流与多来源数据采集闭环。
export function DataCollectionPage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const canManageCollection = hasPermission(currentUser, "baas.manage");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<PaginationState>({ current: 1, pageSize: 8 });
  const [logPagination, setLogPagination] = useState<PaginationState>({ current: 1, pageSize: 8 });
  const [editingRule, setEditingRule] = useState<DataCollectionRuleItem | null>(null);
  const [createVisible, setCreateVisible] = useState(false);

  const rulesQuery = useQuery({
    queryKey: ["data-collection-rules", filters, pagination],
    queryFn: () =>
      listDataCollectionRules({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        status: filters.status,
        sourceType: filters.sourceType,
        sourceScope: filters.sourceScope,
      }),
    enabled: platformReachable,
  });

  const logsQuery = useQuery({
    queryKey: ["data-collection-logs", filters, logPagination],
    queryFn: () =>
      listDataCollectionLogs({
        page: logPagination.current,
        pageSize: logPagination.pageSize,
        keyword: filters.keyword,
        sourceType: filters.sourceType,
        sourceScope: filters.sourceScope,
      }),
    refetchInterval: 5000,
    enabled: platformReachable,
  });

  const devicesQuery = useQuery({
    queryKey: ["data-collection-device-options"],
    queryFn: () => listDevices({ page: 1, pageSize: 100 }),
    enabled: canManageCollection && platformReachable,
  });

  const tenantsQuery = useQuery({
    queryKey: ["data-collection-tenant-options"],
    queryFn: () => listTenants({ page: 1, pageSize: 100 }),
    enabled: canManageCollection && platformReachable,
  });

  const createMutation = useMutation({
    mutationFn: (payload: DataCollectionRulePayload) => createDataCollectionRule(payload),
    onSuccess: () => {
      message.success("创建数据采集规则成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["data-collection-rules"] });
    },
    onError: () => message.error("创建数据采集规则失败"),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      ruleId,
      payload,
    }: {
      ruleId: number;
      payload: DataCollectionRulePayload;
    }) => updateDataCollectionRule(ruleId, payload),
    onSuccess: () => {
      message.success("保存数据采集规则成功");
      setEditingRule(null);
      void queryClient.invalidateQueries({ queryKey: ["data-collection-rules"] });
    },
    onError: () => message.error("保存数据采集规则失败"),
  });

  const deleteMutation = useMutation({
    mutationFn: (ruleId: number) => deleteDataCollectionRule(ruleId),
    onSuccess: () => {
      message.success("删除数据采集规则成功");
      void queryClient.invalidateQueries({ queryKey: ["data-collection-rules"] });
    },
    onError: () => message.error("删除数据采集规则失败"),
  });

  const runMutation = useMutation({
    mutationFn: (ruleId: number) => runDataCollectionRule(ruleId),
    onSuccess: (result) => {
      message.success(result.message);
      void queryClient.invalidateQueries({ queryKey: ["data-collection-rules"] });
      void queryClient.invalidateQueries({ queryKey: ["data-collection-logs"] });
      void queryClient.invalidateQueries({ queryKey: ["data-timeseries"] });
    },
    onError: (error) => message.error(getRequestErrorMessage(error, "执行数据采集规则失败")),
  });

  const rulesUnavailable = !platformReachable || rulesQuery.isError;
  const logsUnavailable = !platformReachable || logsQuery.isError;
  const candidatesUnavailable =
    !platformReachable ||
    devicesQuery.isError ||
    tenantsQuery.isError;
  const candidatesReady =
    !candidatesUnavailable &&
    !devicesQuery.isLoading &&
    !tenantsQuery.isLoading &&
    Boolean(devicesQuery.data) &&
    Boolean(tenantsQuery.data);
  const deviceOptions = useMemo(
    () =>
      (candidatesReady ? devicesQuery.data?.items ?? [] : []).map((device: DeviceItem) => ({
        label: `${device.name}（${device.product_key}）`,
        value: device.id,
      })),
    [candidatesReady, devicesQuery.data],
  );
  const tenantOptions = useMemo(
    () =>
      (candidatesReady ? tenantsQuery.data?.items ?? [] : []).map((tenant: TenantItem) => ({
        label: tenant.workspace_name,
        value: tenant.tenant_code,
      })),
    [candidatesReady, tenantsQuery.data],
  );
  const summary = rulesUnavailable ? undefined : rulesQuery.data?.summary;
  const collectionWriteActionsDisabled =
    !canManageCollection ||
    rulesUnavailable ||
    rulesQuery.isLoading ||
    !rulesQuery.data ||
    !candidatesReady;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "采集规则总数", value: summary?.rule_count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "启用规则", value: summary?.active_rule_count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "采集日志", value: summary?.log_count ?? "-", suffix: "条" }} />
        <StatisticCard statistic={{ title: "采集来源", value: summary?.source_type_count ?? "-", suffix: "类" }} />
      </div>

      <ProCard title="数据采集说明">
        <Typography.Text type="secondary">
          当前页面用于配置状态数据、传感器数据和操作日志采集规则，并查看最近的数据入库日志流。
        </Typography.Text>
      </ProCard>

      {rulesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="采集规则加载失败"
          description={getRequestErrorMessage(rulesQuery.error, "当前无法获取采集规则，请稍后重试")}
          action={<Button onClick={() => void rulesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {logsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="采集日志加载失败"
          description={getRequestErrorMessage(logsQuery.error, "当前无法获取采集日志，请稍后重试")}
          action={<Button onClick={() => void logsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {canManageCollection && (devicesQuery.isError || tenantsQuery.isError) ? (
        <Alert
          showIcon
          type="error"
          message="采集候选项加载失败"
          description="当前无法获取工作空间或设备候选，规则写操作已暂停。"
          action={<Button onClick={() => void Promise.all([devicesQuery.refetch(), tenantsQuery.refetch()])}>重新加载</Button>}
        />
      ) : null}

      {!canManageCollection ? (
        <Alert
          showIcon
          type="info"
          message="当前为只读访问"
          description="当前账号可查看采集规则和日志，不可新建、编辑、删除或立即执行采集规则。"
        />
      ) : null}

      <StandardFilterCard
        title="采集筛选"
        initialValues={initialFilters}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              status: values.status ?? "",
              sourceType: values.sourceType ?? "",
              sourceScope: values.sourceScope ?? "real",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            setLogPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
          <ProFormSelect
            name="sourceScope"
            label="日志范围"
            fieldProps={{ allowClear: false }}
            options={[
              { label: "真实数据", value: "real" },
              { label: "平台样例", value: "sample" },
              { label: "全部数据", value: "all" },
            ]}
          />
          <ProFormText name="keyword" label="关键字" placeholder="规则名称 / 编码 / 日志内容" />
          <ProFormSelect
            name="status"
            label="规则状态"
            options={[
              { label: "启用", value: "active" },
              { label: "停用", value: "disabled" },
            ]}
          />
          <ProFormSelect
            name="sourceType"
            label="采集来源"
            options={[
              { label: "状态数据", value: "status" },
              { label: "传感器数据", value: "sensor" },
              { label: "操作日志", value: "operation" },
            ]}
          />
      </StandardFilterCard>

      <ProCard
        title="采集规则列表"
        extra={
          <Button type="primary" icon={<PlusOutlined />} disabled={collectionWriteActionsDisabled} onClick={() => setCreateVisible(true)}>
            新建规则
          </Button>
        }
      >
        <ProTable<DataCollectionRuleItem>
          rowKey="id"
          search={false}
          options={false}
          dataSource={rulesUnavailable ? [] : rulesQuery.data?.items ?? []}
          loading={rulesQuery.isLoading && !rulesUnavailable}
          locale={{
            emptyText: rulesUnavailable
              ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
              : rulesQuery.isLoading
                ? "采集规则加载中"
                : <Empty description="当前筛选条件下暂无采集规则" />,
          }}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: rulesUnavailable ? 0 : rulesQuery.data?.total ?? 0,
            position: ["bottomRight"],
            onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
          }}
          scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
          columns={[
            {
              title: "规则名称",
              dataIndex: "name",
              width: 180,
              render: (_, record) => <HorizontalText value={record.name} strong maxWidth={160} />,
            },
            {
              title: "规则编码",
              dataIndex: "rule_code",
              width: 170,
              render: (_, record) => <HorizontalText value={record.rule_code} copyable maxWidth={150} />,
            },
            {
              title: "采集来源",
              dataIndex: "source_type",
              width: 120,
              render: (_, record) => renderSourceType(record.source_type),
            },
            {
              title: "设备数量",
              dataIndex: "device_count",
              width: 90,
            },
            {
              title: "采集频率",
              dataIndex: "interval_seconds",
              width: 120,
              render: (_, record) => `${record.interval_seconds} 秒`,
            },
            {
              title: "最近结果",
              dataIndex: "latest_result",
              width: 260,
              render: (_, record) => <HorizontalText value={record.latest_result} maxWidth={220} />,
            },
            {
              title: "最近运行",
              dataIndex: "latest_run_at",
              width: 180,
              render: (_, record) => formatDateTime(record.latest_run_at),
            },
            {
              title: "操作",
              key: "option",
              width: 260,
              fixed: "right",
              render: (_, record) => (
                <Space size={12}>
                  <Popconfirm
                    title="立即执行此采集规则？"
                    description={record.source_type === "sensor" ? "传感器数据由设备接入网关同步，此规则不会生成读数。" : "本次采集结果将直接写入数据服务。"}
                    okText="立即采集"
                    cancelText="取消"
                    disabled={collectionWriteActionsDisabled}
                    onConfirm={() => runMutation.mutate(record.id)}
                  >
                    <Button
                      type="link"
                      icon={<PlayCircleOutlined />}
                      disabled={collectionWriteActionsDisabled}
                      loading={runMutation.isPending && runMutation.variables === record.id}
                    >
                      立即采集
                    </Button>
                  </Popconfirm>
                  <Button type="link" disabled={collectionWriteActionsDisabled} onClick={() => setEditingRule(record)}>
                    编辑
                  </Button>
                  <Button
                    type="link"
                    danger
                    icon={<DeleteOutlined />}
                    disabled={collectionWriteActionsDisabled}
                    onClick={() => deleteMutation.mutate(record.id)}
                  >
                    删除
                  </Button>
                </Space>
              ),
            },
          ]}
        />
      </ProCard>

      <ProCard title="实时日志流">
        <ProTable
          rowKey="id"
          search={false}
          options={false}
          dataSource={logsUnavailable ? [] : logsQuery.data?.items ?? []}
          loading={logsQuery.isLoading && !logsUnavailable}
          locale={{
            emptyText: logsUnavailable
              ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
              : logsQuery.isLoading
                ? "采集日志加载中"
                : <Empty description="当前筛选条件下暂无采集日志" />,
          }}
          pagination={{
            current: logPagination.current,
            pageSize: logPagination.pageSize,
            total: logsUnavailable ? 0 : logsQuery.data?.total ?? 0,
            position: ["bottomRight"],
            onChange: (page, pageSize) => setLogPagination({ current: page, pageSize }),
          }}
          scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
          columns={[
            {
              title: "设备名称",
              dataIndex: "device_name",
              width: 160,
              render: (_, record) => <HorizontalText value={record.device_name} strong maxWidth={140} />,
            },
            {
              title: "数据性质",
              dataIndex: "is_sample",
              width: 110,
              render: (_, record) => record.is_sample ? <Tag>平台样例</Tag> : <Tag color="success">真实数据</Tag>,
            },
            {
              title: "来源",
              dataIndex: "source_type",
              width: 110,
              render: (_, record) => renderSourceType(record.source_type),
            },
            {
              title: "指标类型",
              dataIndex: "metric_type",
              width: 120,
              render: (_, record) => <Tag>{record.metric_type}</Tag>,
            },
            {
              title: "采集值",
              dataIndex: "numeric_value",
              width: 120,
              render: (_, record) => `${record.numeric_value}${record.unit ? ` ${record.unit}` : ""}`,
            },
            {
              title: "上报时间",
              dataIndex: "reported_at",
              width: 180,
              render: (_, record) => formatDateTime(record.reported_at),
            },
            {
              title: "原始载荷",
              dataIndex: "payload_json",
              width: 260,
              render: (_, record) => <HorizontalText value={record.payload_json} maxWidth={220} />,
            },
          ]}
        />
      </ProCard>

      <ModalForm
        title="新建数据采集规则"
        open={canManageCollection && createVisible}
        modalProps={{ destroyOnHidden: true, onCancel: () => setCreateVisible(false) }}
        submitter={{ submitButtonProps: { disabled: collectionWriteActionsDisabled, loading: createMutation.isPending } }}
        onFinish={async (values) => {
          if (collectionWriteActionsDisabled) {
            message.warning("平台服务暂不可达或采集候选尚未就绪，当前无法创建规则");
            return false;
          }
          await createMutation.mutateAsync({
            name: values.name,
            rule_code: values.rule_code,
            source_type: values.source_type,
            metric_types: values.metric_types,
            tenant_code: values.tenant_code,
            device_ids: values.device_ids,
            interval_seconds: values.interval_seconds,
            status: values.status,
            created_by: currentUser?.display_name ?? "系统管理员",
          });
          return true;
        }}
      >
        <ProFormText name="name" label="规则名称" rules={[{ required: true }]} />
        <ProFormText name="rule_code" label="规则编码" />
        <ProFormSelect
          name="source_type"
          label="采集来源"
          rules={[{ required: true }]}
          options={[
            { label: "状态数据", value: "status" },
            { label: "传感器数据", value: "sensor" },
            { label: "操作日志", value: "operation" },
          ]}
        />
        <ProFormSelect
          name="metric_types"
          label="指标类型"
          mode="multiple"
          options={[
            { label: "online_rate", value: "online_rate" },
            { label: "response_time", value: "response_time" },
            { label: "temperature", value: "temperature" },
            { label: "humidity", value: "humidity" },
            { label: "pm25", value: "pm25" },
            { label: "command_count", value: "command_count" },
            { label: "success_rate", value: "success_rate" },
            { label: "energy_kwh", value: "energy_kwh" },
          ]}
        />
        <ProFormSelect name="tenant_code" label="所属工作空间" options={tenantOptions} />
        <ProFormSelect name="device_ids" label="采集设备" mode="multiple" options={deviceOptions} />
        <ProFormDigit name="interval_seconds" label="采集频率（秒）" min={5} initialValue={60} />
        <ProFormSelect
          name="status"
          label="规则状态"
          initialValue="disabled"
          options={[
            { label: "启用", value: "active" },
            { label: "停用", value: "disabled" },
          ]}
        />
      </ModalForm>

      <ModalForm
        title="编辑数据采集规则"
        open={canManageCollection && Boolean(editingRule)}
        initialValues={editingRule ?? undefined}
        modalProps={{ destroyOnHidden: true, onCancel: () => setEditingRule(null) }}
        submitter={{ submitButtonProps: { disabled: collectionWriteActionsDisabled, loading: updateMutation.isPending } }}
        onFinish={async (values) => {
          if (!editingRule || collectionWriteActionsDisabled) {
            if (collectionWriteActionsDisabled) {
              message.warning("平台服务暂不可达或采集候选尚未就绪，当前无法保存规则");
            }
            return false;
          }

          await updateMutation.mutateAsync({
            ruleId: editingRule.id,
            payload: {
              name: values.name,
              rule_code: values.rule_code,
              source_type: values.source_type,
              metric_types: values.metric_types,
              tenant_code: values.tenant_code,
              device_ids: values.device_ids,
              interval_seconds: values.interval_seconds,
              status: values.status,
              created_by: currentUser?.display_name ?? editingRule.created_by,
            },
          });
          return true;
        }}
      >
        <ProFormText name="name" label="规则名称" rules={[{ required: true }]} />
        <ProFormText name="rule_code" label="规则编码" />
        <ProFormSelect
          name="source_type"
          label="采集来源"
          rules={[{ required: true }]}
          options={[
            { label: "状态数据", value: "status" },
            { label: "传感器数据", value: "sensor" },
            { label: "操作日志", value: "operation" },
          ]}
        />
        <ProFormSelect
          name="metric_types"
          label="指标类型"
          mode="multiple"
          options={[
            { label: "online_rate", value: "online_rate" },
            { label: "response_time", value: "response_time" },
            { label: "temperature", value: "temperature" },
            { label: "humidity", value: "humidity" },
            { label: "pm25", value: "pm25" },
            { label: "command_count", value: "command_count" },
            { label: "success_rate", value: "success_rate" },
            { label: "energy_kwh", value: "energy_kwh" },
          ]}
        />
        <ProFormSelect name="tenant_code" label="所属工作空间" options={tenantOptions} />
        <ProFormSelect name="device_ids" label="采集设备" mode="multiple" options={deviceOptions} />
        <ProFormDigit name="interval_seconds" label="采集频率（秒）" min={5} />
        <ProFormSelect
          name="status"
          label="规则状态"
          options={[
            { label: "启用", value: "active" },
            { label: "停用", value: "disabled" },
          ]}
        />
      </ModalForm>
    </Space>
  );
}
