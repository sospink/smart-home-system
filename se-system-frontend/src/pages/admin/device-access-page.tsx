import {
  ModalForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Empty, Popconfirm, Space, Tag, message } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import {
  createDeviceAccessPolicy,
  deleteDeviceAccessPolicy,
  listDeviceAccessPolicies,
  updateDeviceAccessPolicy,
} from "../../services/device-access";
import { listDevices } from "../../services/devices";
import { listProjects } from "../../services/projects";
import { listTenants } from "../../services/tenants";
import { listUsers } from "../../services/users";
import { useAuthStore } from "../../stores/auth-store";
import type {
  DeviceAccessPolicyItem,
  DeviceAccessPolicyPayload,
  DeviceItem,
  TenantItem,
  UserListItem,
  AppProjectItem,
} from "../../types/api";

interface DeviceAccessFilters {
  keyword: string;
  tenantCode: string;
  targetType: "" | "user" | "project";
}

interface DeviceAccessPagination {
  current: number;
  pageSize: number;
}

function formatDateTime(value: string) {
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

function renderAccessLevel(level: DeviceAccessPolicyItem["access_level"]) {
  if (level === "manage") {
    return <Tag color="red">管理</Tag>;
  }
  if (level === "control") {
    return <Tag color="blue">控制</Tag>;
  }
  return <Tag color="default">只读</Tag>;
}

// 合同第56条：设备访问权限控制页必须支持用户或应用可访问设备范围的配置与保存。
export function DeviceAccessPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState<DeviceAccessFilters>({
    keyword: "",
    tenantCode: user?.tenant_code ?? "",
    targetType: "",
  });
  const [pagination, setPagination] = useState<DeviceAccessPagination>({
    current: 1,
    pageSize: 8,
  });
  const [editorVisible, setEditorVisible] = useState(false);
  const [editingPolicy, setEditingPolicy] =
    useState<DeviceAccessPolicyItem | null>(null);
  const [formTenantCode, setFormTenantCode] = useState("");
  const [formTargetType, setFormTargetType] = useState<"user" | "project">(
    "user",
  );

  const tenantsQuery = useQuery({
    queryKey: ["tenants", "device-access"],
    queryFn: () =>
      listTenants({
        page: 1,
        pageSize: 100,
      }),
  });

  const currentTenant = useMemo(
    () =>
      tenantsQuery.data?.items.find((item) => item.tenant_code === user?.tenant_code) ??
      tenantsQuery.data?.items.find((item) => item.is_current) ??
      null,
    [tenantsQuery.data, user?.tenant_code],
  );
  const activeTenantCode = user?.tenant_code || currentTenant?.tenant_code || "";

  const policiesQuery = useQuery({
    queryKey: ["device-access-policies", filters, pagination, activeTenantCode],
    queryFn: () =>
      listDeviceAccessPolicies({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        tenantCode: activeTenantCode,
        targetType: filters.targetType,
      }),
  });

  const usersQuery = useQuery({
    queryKey: ["users", "device-access", formTenantCode],
    queryFn: () =>
      listUsers({
        page: 1,
        pageSize: 100,
        tenantCode: formTenantCode,
      }),
    enabled: editorVisible && formTargetType === "user",
  });

  const projectsQuery = useQuery({
    queryKey: ["projects", "device-access", formTenantCode],
    queryFn: () =>
      listProjects({
        page: 1,
        pageSize: 100,
        tenantCode: formTenantCode,
      }),
    enabled: editorVisible && formTargetType === "project",
  });

  const devicesQuery = useQuery({
    queryKey: ["devices", "device-access", formTenantCode],
    queryFn: () =>
      listDevices({
        page: 1,
        pageSize: 100,
        tenantCode: formTenantCode,
      }),
    enabled: editorVisible && Boolean(formTenantCode),
  });

  const policyItems = useMemo(
    () => policiesQuery.data?.items ?? [],
    [policiesQuery.data],
  );
  const policySummary = policiesQuery.data?.summary;
  const platformUnavailable =
    !connectivity.browserOnline || !connectivity.backendReachable;
  const policyDataUnavailable = policiesQuery.isError || platformUnavailable;
  const policyStatsUnavailable = policyDataUnavailable || !policiesQuery.data;
  const tenantDataUnavailable =
    tenantsQuery.isError || platformUnavailable || !tenantsQuery.data;
  const policyActionsUnavailable =
    policyStatsUnavailable || tenantDataUnavailable || !activeTenantCode;

  const tenantOptions = useMemo(
    () =>
      (tenantsQuery.data?.items ?? []).map((item: TenantItem) => ({
        label: `${item.workspace_name}（${item.tenant_code}）`,
        value: item.tenant_code,
      })),
    [tenantsQuery.data],
  );
  const currentTenantOptions = useMemo(
    () => tenantOptions.filter((item) => item.value === activeTenantCode),
    [activeTenantCode, tenantOptions],
  );

  const userOptions = useMemo(
    () =>
      (usersQuery.data?.items ?? []).map((item: UserListItem) => ({
        label: `${item.display_name}（${item.username}）`,
        value: item.id,
      })),
    [usersQuery.data],
  );

  const projectOptions = useMemo(
    () =>
      (projectsQuery.data?.items ?? []).map((item: AppProjectItem) => ({
        label: `${item.name}（${item.project_code}）`,
        value: item.id,
      })),
    [projectsQuery.data],
  );

  const deviceOptions = useMemo(
    () =>
      (devicesQuery.data?.items ?? []).map((item: DeviceItem) => ({
        label: `${item.name}（${item.product_key}）`,
        value: item.id,
      })),
    [devicesQuery.data],
  );
  const targetOptionsQuery =
    formTargetType === "user" ? usersQuery : projectsQuery;
  const editorDependenciesUnavailable =
    policyActionsUnavailable ||
    targetOptionsQuery.isError ||
    !targetOptionsQuery.data ||
    devicesQuery.isError ||
    !devicesQuery.data;

  const openCreateModal = () => {
    const tenantCode = activeTenantCode;
    setEditingPolicy(null);
    setFormTenantCode(tenantCode);
    setFormTargetType("user");
    setEditorVisible(true);
  };

  const openEditModal = (policy: DeviceAccessPolicyItem) => {
    setEditingPolicy(policy);
    setFormTenantCode(policy.tenant_code);
    setFormTargetType(policy.target_type);
    setEditorVisible(true);
  };

  const createMutation = useMutation({
    mutationFn: (payload: DeviceAccessPolicyPayload) =>
      createDeviceAccessPolicy(payload),
    onSuccess: () => {
      message.success("创建设备访问策略成功");
      setEditorVisible(false);
      setEditingPolicy(null);
      void queryClient.invalidateQueries({
        queryKey: ["device-access-policies"],
      });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "创建设备访问策略失败")),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      policyId,
      payload,
    }: {
      policyId: number;
      payload: DeviceAccessPolicyPayload;
    }) => updateDeviceAccessPolicy(policyId, payload),
    onSuccess: () => {
      message.success("保存设备访问策略成功");
      setEditorVisible(false);
      setEditingPolicy(null);
      void queryClient.invalidateQueries({
        queryKey: ["device-access-policies"],
      });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "保存设备访问策略失败")),
  });

  const deleteMutation = useMutation({
    mutationFn: (policyId: number) => deleteDeviceAccessPolicy(policyId),
    onSuccess: () => {
      message.success("删除设备访问策略成功");
      void queryClient.invalidateQueries({
        queryKey: ["device-access-policies"],
      });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "删除设备访问策略失败")),
  });

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "策略总数",
            value: policiesQuery.data?.total ?? 0,
            suffix: policyStatsUnavailable ? undefined : "条",
            formatter: policyStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "用户授权策略",
            value: policySummary?.user_policy_count ?? 0,
            suffix: policyStatsUnavailable ? undefined : "条",
            formatter: policyStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "应用授权策略",
            value: policySummary?.project_policy_count ?? 0,
            suffix: policyStatsUnavailable ? undefined : "条",
            formatter: policyStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "唯一授权设备",
            value: policySummary?.unique_device_count ?? 0,
            suffix: policyStatsUnavailable ? undefined : "台",
            formatter: policyStatsUnavailable ? () => "-" : undefined,
          }}
        />
      </div>

      <StandardFilterCard
        title="权限筛选"
        initialValues={{ ...filters, tenantCode: activeTenantCode }}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              tenantCode: values.tenantCode ?? "",
              targetType: values.targetType ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
          <ProFormSelect
            name="tenantCode"
            label="工作空间"
            options={currentTenantOptions}
            disabled
            placeholder="全部工作空间"
          />
          <ProFormSelect
            name="targetType"
            label="授权主体"
            options={[
              { label: "用户", value: "user" },
              { label: "应用", value: "project" },
            ]}
            placeholder="全部主体"
          />
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="工作空间 / 授权对象 / 设备名称"
          />
      </StandardFilterCard>

      {tenantsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="当前工作空间信息加载失败"
          description={getRequestErrorDescription(
            tenantsQuery.error,
            "当前无法确认设备访问策略所属的工作空间，请稍后重试。",
          )}
          action={(
            <Button size="small" onClick={() => void tenantsQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      {policiesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="设备访问权限加载失败"
          description={getRequestErrorDescription(
            policiesQuery.error,
            "请检查后端服务或网络连接后重试",
          )}
          action={
            <Button size="small" onClick={() => void policiesQuery.refetch()}>
              重新加载
            </Button>
          }
        />
      ) : null}

      <ProTable<DeviceAccessPolicyItem>
        rowKey="id"
        search={false}
        options={false}
        loading={policiesQuery.isLoading || policiesQuery.isFetching}
        dataSource={policyItems}
        headerTitle="设备访问权限矩阵"
        toolBarRender={() => [
          currentTenant ? (
            <Tag key="current-tenant" color="blue" bordered={false}>
              {currentTenant.workspace_name}
            </Tag>
          ) : null,
          <Button
            key="create-policy"
            type="primary"
            disabled={
              policyActionsUnavailable ||
              !hasPermission(user, "device.access.manage")
            }
            onClick={openCreateModal}
          >
            新建授权策略
          </Button>,
        ]}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        locale={{
          emptyText: (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={
                policyDataUnavailable
                  ? "平台服务暂不可达，正在等待自动恢复"
                  : filters.keyword || filters.targetType
                    ? "没有符合筛选条件的授权策略"
                    : "当前工作空间暂无授权策略"
              }
            />
          ),
        }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: policiesQuery.data?.total ?? 0,
          position: ["bottomRight"],
          showSizeChanger: true,
          onChange: (page, pageSize) =>
            setPagination({
              current: page,
              pageSize,
            }),
        }}
        columns={[
          {
            title: "工作空间",
            dataIndex: "tenant_name",
            width: 180,
            render: (_, record) => (
              <div className="table-inline-cell">
                <HorizontalText value={record.tenant_name} maxWidth={120} />
                <Tag>{record.tenant_code}</Tag>
              </div>
            ),
          },
          {
            title: "授权主体",
            dataIndex: "target_type",
            width: 220,
            render: (_, record) => (
              <div className="table-inline-cell">
                <Tag color={record.target_type === "user" ? "blue" : "purple"}>
                  {record.target_type === "user" ? "用户" : "应用"}
                </Tag>
                <HorizontalText
                  value={record.target_name}
                  strong
                  maxWidth={108}
                />
                <Tag>{record.target_code}</Tag>
              </div>
            ),
          },
          {
            title: "访问级别",
            dataIndex: "access_level",
            width: 120,
            render: (_, record) => renderAccessLevel(record.access_level),
          },
          {
            title: "设备范围",
            dataIndex: "device_names",
            width: 320,
            render: (_, record) => (
              <div className="table-tag-list">
                {record.device_names.slice(0, 4).map((deviceName) => (
                  <Tag key={`${record.id}-${deviceName}`}>{deviceName}</Tag>
                ))}
                {record.device_count > 4 ? (
                  <Tag>+{record.device_count - 4}</Tag>
                ) : null}
              </div>
            ),
          },
          {
            title: "策略说明",
            dataIndex: "description",
            width: 220,
            render: (_, record) => (
              <HorizontalText
                value={record.description || "未填写"}
                maxWidth={180}
              />
            ),
          },
          {
            title: "最近更新",
            dataIndex: "updated_at",
            width: 180,
            render: (_, record) => (
              <HorizontalText
                value={formatDateTime(record.updated_at)}
                maxWidth={136}
              />
            ),
          },
          {
            title: "操作",
            key: "actions",
            width: 170,
            fixed: "right",
            render: (_, record) => (
              <div className="table-inline-actions">
                <Button
                  size="small"
                  type="link"
                  disabled={
                    policyActionsUnavailable ||
                    !hasPermission(user, "device.access.manage")
                  }
                  onClick={() => openEditModal(record)}
                >
                  编辑
                </Button>
                <Popconfirm
                  title="确认删除这条授权策略吗？"
                  onConfirm={() => deleteMutation.mutate(record.id)}
                >
                  <Button
                    size="small"
                    type="link"
                    danger
                    disabled={
                      policyActionsUnavailable ||
                      !hasPermission(user, "device.access.manage")
                    }
                    loading={deleteMutation.isPending}
                  >
                    删除
                  </Button>
                </Popconfirm>
              </div>
            ),
          },
        ]}
      />

      <ModalForm<DeviceAccessPolicyPayload>
        title={editingPolicy ? "编辑设备访问策略" : "新建设备访问策略"}
        open={editorVisible}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => {
            setEditorVisible(false);
            setEditingPolicy(null);
          },
        }}
        submitter={{
          submitButtonProps: { disabled: editorDependenciesUnavailable },
        }}
        initialValues={
          editingPolicy
            ? {
                tenant_code: editingPolicy.tenant_code,
                target_type: editingPolicy.target_type,
                target_id: editingPolicy.target_id,
                access_level: editingPolicy.access_level,
                device_ids: editingPolicy.device_ids,
                description: editingPolicy.description,
              }
            : {
                tenant_code:
                  formTenantCode || activeTenantCode,
                target_type: formTargetType,
                access_level: "view",
              }
        }
        onValuesChange={(changedValues) => {
          if (typeof changedValues.tenant_code === "string") {
            setFormTenantCode(changedValues.tenant_code);
          }
          if (changedValues.target_type) {
            setFormTargetType(changedValues.target_type as "user" | "project");
          }
        }}
        onFinish={async (values) => {
          if (editorDependenciesUnavailable) {
            message.warning("授权候选数据尚未就绪，当前无法保存设备访问策略");
            return false;
          }

          const payload: DeviceAccessPolicyPayload = {
            tenant_code: values.tenant_code,
            target_type: values.target_type!,
            target_id: Number(values.target_id),
            access_level: values.access_level!,
            device_ids: (values.device_ids ?? []).map((item) => Number(item)),
            description: values.description,
            created_by: user?.display_name ?? user?.username ?? "系统管理员",
          };

          if (editingPolicy) {
            await updateMutation.mutateAsync({
              policyId: editingPolicy.id,
              payload,
            });
          } else {
            await createMutation.mutateAsync(payload);
          }

          return true;
        }}
      >
        {tenantsQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="工作空间候选加载失败"
            description="无法确认当前授权策略所属的工作空间。"
            action={(
              <Button size="small" onClick={() => void tenantsQuery.refetch()}>
                重试
              </Button>
            )}
          />
        ) : null}
        {targetOptionsQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message={`${formTargetType === "user" ? "用户" : "应用项目"}候选加载失败`}
            description={`无法获取当前工作空间下的${formTargetType === "user" ? "用户" : "应用项目"}，请重试。`}
            action={(
              <Button
                size="small"
                onClick={() => void targetOptionsQuery.refetch()}
              >
                重试
              </Button>
            )}
          />
        ) : null}
        {devicesQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="设备候选加载失败"
            description="无法获取当前工作空间下可授权的设备，请重试。"
            action={(
              <Button size="small" onClick={() => void devicesQuery.refetch()}>
                重试
              </Button>
            )}
          />
        ) : null}
        <ProFormSelect
          name="tenant_code"
          label="工作空间"
          rules={[{ required: true, message: "请选择工作空间" }]}
          options={currentTenantOptions}
          disabled
          placeholder="请选择工作空间"
        />
        <ProFormSelect
          name="target_type"
          label="授权主体"
          rules={[{ required: true, message: "请选择授权主体类型" }]}
          options={[
            { label: "用户", value: "user" },
            { label: "应用", value: "project" },
          ]}
          placeholder="请选择授权主体类型"
        />
        <ProFormSelect
          name="target_id"
          label="授权对象"
          rules={[{ required: true, message: "请选择授权对象" }]}
          options={formTargetType === "user" ? userOptions : projectOptions}
          disabled={targetOptionsQuery.isError || platformUnavailable}
          placeholder={
            formTargetType === "user" ? "请选择用户" : "请选择应用项目"
          }
          fieldProps={{
            loading: targetOptionsQuery.isLoading || targetOptionsQuery.isFetching,
            showSearch: true,
            optionFilterProp: "label",
          }}
        />
        <ProFormSelect
          name="access_level"
          label="访问级别"
          rules={[{ required: true, message: "请选择访问级别" }]}
          options={[
            { label: "只读", value: "view" },
            { label: "控制", value: "control" },
            { label: "管理", value: "manage" },
          ]}
          placeholder="请选择访问级别"
        />
        <ProFormSelect
          name="device_ids"
          label="设备范围"
          rules={[{ required: true, message: "请至少选择一个设备" }]}
          mode="multiple"
          options={deviceOptions}
          disabled={devicesQuery.isError || platformUnavailable}
          placeholder={formTenantCode ? "请选择可访问设备" : "请先选择工作空间"}
          fieldProps={{
            loading: devicesQuery.isLoading || devicesQuery.isFetching,
            maxTagCount: 3,
            showSearch: true,
            optionFilterProp: "label",
          }}
        />
        <ProFormTextArea
          name="description"
          label="策略说明"
          placeholder="补充当前主体可访问设备范围的用途说明"
        />
      </ModalForm>
    </Space>
  );
}
