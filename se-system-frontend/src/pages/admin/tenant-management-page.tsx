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
import { Button, Space, Tag, Typography, message } from "antd";
import { useMemo, useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { hasPermission } from "../../lib/permissions";
import { createTenant, listTenants, switchTenant, updateTenant } from "../../services/tenants";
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
    onError: () => message.error("创建工作空间失败，请检查租户编码是否重复"),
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
    onError: () => message.error("保存工作空间失败"),
  });

  const switchMutation = useMutation({
    mutationFn: (tenantId: number) => switchTenant(tenantId),
    onSuccess: (payload) => {
      message.success("切换当前工作空间成功");
      updateUser(payload.user);
      void queryClient.invalidateQueries({ queryKey: ["tenants"] });
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      void queryClient.invalidateQueries({ queryKey: ["users"] });
      void queryClient.invalidateQueries({ queryKey: ["device-access-policies"] });
      void queryClient.invalidateQueries({ queryKey: ["projects"] });
    },
    onError: () => message.error("切换当前工作空间失败"),
  });

  const tenantItems = useMemo(() => tenantsQuery.data?.items ?? [], [tenantsQuery.data]);
  const activeCount = tenantItems.filter((item) => item.status === "active").length;
  const currentTenant = tenantItems.find((item) => item.is_current) ?? null;
  const totalMembers = tenantItems.reduce((sum, item) => sum + item.member_count, 0);

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "租户总数", value: tenantsQuery.data?.total ?? 0, suffix: "个" }} />
        <StatisticCard statistic={{ title: "启用工作空间", value: activeCount, suffix: "个" }} />
        <StatisticCard statistic={{ title: "团队成员", value: totalMembers, suffix: "人" }} />
        <StatisticCard statistic={{ title: "当前工作空间", value: currentTenant?.name ?? "未选择" }} />
      </div>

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
        {currentTenant ? (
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

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          initialValues={filters}
          submitter={{
            searchConfig: {
              submitText: "工作空间筛选",
              resetText: "重置条件",
            },
          }}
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
        </QueryFilter>
      </ProCard>

      <ProTable<TenantItem>
        rowKey="id"
        search={false}
        options={false}
        loading={tenantsQuery.isLoading}
        dataSource={tenantItems}
        headerTitle="多租户工作空间列表"
        toolBarRender={() => [
          <Button
            key="create-tenant"
            type="primary"
            disabled={!hasPermission(user, "tenant.manage")}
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
                  disabled={!hasPermission(user, "tenant.manage")}
                  onClick={() => setEditingTenant(record)}
                >
                  编辑
                </Button>
                <Button
                  size="small"
                  type="link"
                  disabled={record.is_current || !hasPermission(user, "tenant.manage")}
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
          destroyOnClose: true,
          onCancel: () => setCreateVisible(false),
        }}
        onFinish={async (values) => {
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
          destroyOnClose: true,
          onCancel: () => setEditingTenant(null),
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
          if (!editingTenant) {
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
