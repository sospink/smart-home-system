import {
  ModalForm,
  ProCard,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Empty, Space, Tag, Typography, message } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import { createTenant, listTenants, switchTenant, updateTenant } from "../../services/tenants";
import { useActiveProjectStore } from "../../stores/active-project-store";
import { useAuthStore } from "../../stores/auth-store";
import type { TenantItem, TenantPayload } from "../../types/api";

interface TenantFilters {
  keyword: string;
  status: string;
}

interface TenantPagination {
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

// 合同第53条：多租户管理页必须支持项目组工作空间查看、编辑与切换入口。
export function TenantManagementPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const updateUser = useAuthStore((state) => state.updateUser);
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState<TenantFilters>({
    keyword: "",
    status: "",
  });
  const [pagination, setPagination] = useState<TenantPagination>({
    current: 1,
    pageSize: 8,
  });
  const [createVisible, setCreateVisible] = useState(false);
  const [editingTenant, setEditingTenant] = useState<TenantItem | null>(null);

  const tenantsQuery = useQuery({
    queryKey: ["tenants", filters, pagination],
    queryFn: () =>
      listTenants({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        status: filters.status,
      }),
  });

  const createMutation = useMutation({
    mutationFn: (payload: TenantPayload) => createTenant(payload),
    onSuccess: () => {
      message.success("创建工作空间成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["tenants"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "创建工作空间失败，请检查租户编码是否重复")),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      tenantId,
      payload,
    }: {
      tenantId: number;
      payload: TenantPayload;
    }) => updateTenant(tenantId, payload),
    onSuccess: () => {
      message.success("保存工作空间成功");
      setEditingTenant(null);
      void queryClient.invalidateQueries({ queryKey: ["tenants"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "保存工作空间失败")),
  });

  const switchMutation = useMutation({
    mutationFn: (tenantId: number) => switchTenant(tenantId),
    onSuccess: async (payload) => {
      await queryClient.cancelQueries();
      queryClient.clear();
      setActiveProjectId(null);
      updateUser(payload.user);
      message.success("切换当前工作空间成功");
    },
    onError: () => message.error("切换当前工作空间失败"),
  });

  const tenantItems = useMemo(() => tenantsQuery.data?.items ?? [], [tenantsQuery.data]);
  const activeCount = tenantItems.filter((item) => item.status === "active").length;
  const currentTenant = tenantItems.find((item) => item.is_current) ?? null;
  const totalMembers = tenantItems.reduce((sum, item) => sum + item.member_count, 0);
  const platformUnavailable =
    !connectivity.browserOnline || !connectivity.backendReachable;
  const tenantDataUnavailable = tenantsQuery.isError || platformUnavailable;
  const tenantStatsUnavailable = tenantDataUnavailable || !tenantsQuery.data;
  const tenantActionsUnavailable = tenantStatsUnavailable;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "租户总数",
            value: tenantsQuery.data?.total ?? 0,
            suffix: tenantStatsUnavailable ? undefined : "个",
            formatter: tenantStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "启用工作空间",
            value: activeCount,
            suffix: tenantStatsUnavailable ? undefined : "个",
            formatter: tenantStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "团队成员",
            value: totalMembers,
            suffix: tenantStatsUnavailable ? undefined : "人",
            formatter: tenantStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前工作空间",
            value: currentTenant?.name ?? "未选择",
            formatter: tenantStatsUnavailable ? () => "-" : undefined,
          }}
        />
      </div>

      {tenantsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="多租户工作空间加载失败"
          description={getRequestErrorDescription(
            tenantsQuery.error,
            "当前无法获取工作空间数据，请稍后重试。",
          )}
          action={(
            <Button size="small" onClick={() => void tenantsQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      <ProCard
        title="当前工作空间"
        extra={
          currentTenant ? (
            <Tag color="success" bordered={false}>
              当前激活
            </Tag>
          ) : null
        }
      >
        {tenantDataUnavailable ? (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="平台服务暂不可达，当前工作空间无法确认"
          />
        ) : currentTenant ? (
          <Space direction="vertical" size={8} style={{ width: "100%" }}>
            <HorizontalText value={currentTenant.workspace_name} strong maxWidth={520} />
            <Typography.Text type="secondary">
              当前工作空间负责 {currentTenant.project_count} 个应用项目，成员 {currentTenant.member_count} 人。
            </Typography.Text>
          </Space>
        ) : (
          <Typography.Text type="secondary">当前还没有激活的工作空间。</Typography.Text>
        )}
      </ProCard>

      <StandardFilterCard
        title="工作空间筛选"
        initialValues={filters}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              status: values.status ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="租户编码 / 租户名称 / 工作空间"
          />
          <ProFormSelect
            name="status"
            label="状态"
            options={[
              { label: "启用", value: "active" },
              { label: "停用", value: "disabled" },
            ]}
            placeholder="全部状态"
          />
      </StandardFilterCard>

      <ProTable<TenantItem>
        rowKey="id"
        search={false}
        options={false}
        loading={tenantsQuery.isLoading || tenantsQuery.isFetching}
        dataSource={tenantItems}
        locale={{
          emptyText: tenantDataUnavailable
            ? "平台服务暂不可达，正在等待自动恢复"
            : "当前筛选条件下暂无工作空间记录",
        }}
        headerTitle="多租户工作空间列表"
        toolBarRender={() => [
          <Button
            key="create-tenant"
            type="primary"
            disabled={
              tenantActionsUnavailable || !hasPermission(user, "tenant.manage")
            }
            onClick={() => setCreateVisible(true)}
          >
            新建工作空间
          </Button>,
        ]}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: tenantsQuery.data?.total ?? 0,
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
            title: "租户编码",
            dataIndex: "tenant_code",
            width: 160,
            render: (_, record) => <HorizontalText value={record.tenant_code} strong maxWidth={120} />,
          },
          {
            title: "租户名称",
            dataIndex: "name",
            width: 160,
            render: (_, record) => <HorizontalText value={record.name} maxWidth={120} />,
          },
          {
            title: "工作空间",
            dataIndex: "workspace_name",
            width: 220,
            render: (_, record) => (
              <div className="table-inline-cell">
                <HorizontalText value={record.workspace_name} maxWidth={160} />
                {record.is_current ? <Tag color="green">当前</Tag> : null}
              </div>
            ),
          },
          {
            title: "状态",
            dataIndex: "status",
            width: 100,
            render: (_, record) => (
              <Tag color={record.status === "active" ? "success" : "default"}>
                {record.status === "active" ? "启用" : "停用"}
              </Tag>
            ),
          },
          {
            title: "负责人",
            dataIndex: "owner_name",
            width: 120,
            render: (_, record) => <HorizontalText value={record.owner_name} maxWidth={88} />,
          },
          {
            title: "成员数",
            dataIndex: "member_count",
            width: 100,
          },
          {
            title: "项目数",
            dataIndex: "project_count",
            width: 100,
          },
          {
            title: "最近更新",
            dataIndex: "updated_at",
            width: 180,
            render: (_, record) => (
              <HorizontalText value={formatDateTime(record.updated_at)} maxWidth={136} />
            ),
          },
          {
            title: "操作",
            key: "actions",
            width: 180,
            fixed: "right",
            render: (_, record) => (
              <div className="table-inline-actions">
                <Button
                  size="small"
                  type="link"
                  disabled={
                    tenantActionsUnavailable ||
                    !hasPermission(user, "tenant.manage")
                  }
                  onClick={() => setEditingTenant(record)}
                >
                  编辑
                </Button>
                <Button
                  size="small"
                  type="link"
                  disabled={
                    tenantActionsUnavailable ||
                    record.is_current ||
                    !hasPermission(user, "tenant.manage")
                  }
                  loading={switchMutation.isPending}
                  onClick={() => switchMutation.mutate(record.id)}
                >
                  切换
                </Button>
              </div>
            ),
          },
        ]}
      />

      <ModalForm<TenantPayload>
        title="新建工作空间"
        open={createVisible}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setCreateVisible(false),
        }}
        submitter={{
          submitButtonProps: { disabled: tenantActionsUnavailable },
        }}
        onFinish={async (values) => {
          if (tenantActionsUnavailable) {
            message.warning("平台服务暂不可达，当前无法创建工作空间");
            return false;
          }

          await createMutation.mutateAsync({
            tenant_code: values.tenant_code!,
            name: values.name!,
            workspace_name: values.workspace_name!,
            status: values.status as "active" | "disabled",
            owner_name: values.owner_name,
            member_count: values.member_count,
            project_count: values.project_count,
            description: values.description,
          });
          return true;
        }}
      >
        <ProFormText name="tenant_code" label="租户编码" rules={[{ required: true }]} />
        <ProFormText name="name" label="租户名称" rules={[{ required: true }]} />
        <ProFormText
          name="workspace_name"
          label="工作空间名称"
          rules={[{ required: true }]}
        />
        <ProFormSelect
          name="status"
          label="状态"
          initialValue="active"
          options={[
            { label: "启用", value: "active" },
            { label: "停用", value: "disabled" },
          ]}
        />
        <ProFormText name="owner_name" label="负责人" initialValue="系统管理员" />
        <ProFormDigit name="member_count" label="成员数" min={0} initialValue={1} />
        <ProFormDigit name="project_count" label="项目数" min={0} initialValue={0} />
        <ProFormTextArea name="description" label="工作空间说明" />
      </ModalForm>

      <ModalForm<TenantPayload>
        title="编辑工作空间"
        open={Boolean(editingTenant)}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setEditingTenant(null),
        }}
        submitter={{
          submitButtonProps: { disabled: tenantActionsUnavailable },
        }}
        initialValues={
          editingTenant
            ? {
                tenant_code: editingTenant.tenant_code,
                name: editingTenant.name,
                workspace_name: editingTenant.workspace_name,
                status: editingTenant.status,
                owner_name: editingTenant.owner_name,
                member_count: editingTenant.member_count,
                project_count: editingTenant.project_count,
                description: editingTenant.description,
              }
            : undefined
        }
        onFinish={async (values) => {
          if (!editingTenant || tenantActionsUnavailable) {
            if (tenantActionsUnavailable) {
              message.warning("平台服务暂不可达，当前无法保存工作空间");
            }
            return false;
          }

          await updateMutation.mutateAsync({
            tenantId: editingTenant.id,
            payload: {
              tenant_code: values.tenant_code!,
              name: values.name!,
              workspace_name: values.workspace_name!,
              status: values.status as "active" | "disabled",
              owner_name: values.owner_name,
              member_count: values.member_count,
              project_count: values.project_count,
              description: values.description,
            },
          });

          return true;
        }}
      >
        <ProFormText
          name="tenant_code"
          label="租户编码"
          rules={[{ required: true }]}
          fieldProps={{ disabled: true }}
          extra="创建后不可修改"
        />
        <ProFormText name="name" label="租户名称" rules={[{ required: true }]} />
        <ProFormText
          name="workspace_name"
          label="工作空间名称"
          rules={[{ required: true }]}
        />
        <ProFormSelect
          name="status"
          label="状态"
          options={[
            { label: "启用", value: "active" },
            { label: "停用", value: "disabled" },
          ]}
        />
        <ProFormText name="owner_name" label="负责人" />
        <ProFormDigit name="member_count" label="成员数" min={0} />
        <ProFormDigit name="project_count" label="项目数" min={0} />
        <ProFormTextArea name="description" label="工作空间说明" />
      </ModalForm>
    </Space>
  );
}
