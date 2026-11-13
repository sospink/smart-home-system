import {
  ModalForm,
  ProCard,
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
import { createRole, listRoles, updateRole } from "../../services/roles";
import { useAuthStore } from "../../stores/auth-store";
import type { RoleItem, RolePayload } from "../../types/api";

interface RoleFilters {
  keyword: string;
}

interface RolePagination {
  current: number;
  pageSize: number;
}

const permissionOptions = [
  { label: "租户管理", value: "tenant.manage" },
  { label: "角色管理", value: "role.manage" },
  { label: "用户管理", value: "user.manage" },
  { label: "设备管理", value: "device.manage" },
  { label: "场景管理", value: "scene.manage" },
  { label: "BaaS 服务管理", value: "baas.manage" },
  { label: "设备访问控制", value: "device.access.manage" },
  { label: "项目管理", value: "project.manage" },
  { label: "发布管理", value: "release.manage" },
  { label: "开发资源查看", value: "developer.resource.view" },
  { label: "设备查看", value: "device.view" },
  { label: "设备访问查看", value: "device.access.view" },
  { label: "租户查看", value: "tenant.view" },
  { label: "审计查看", value: "audit.view" },
];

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

// 合同第54条：角色权限管理页必须支持管理员、开发者角色查看与权限配置。
export function RoleManagementPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const updateUser = useAuthStore((state) => state.updateUser);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState<RoleFilters>({ keyword: "" });
  const [pagination, setPagination] = useState<RolePagination>({
    current: 1,
    pageSize: 8,
  });
  const [createVisible, setCreateVisible] = useState(false);
  const [editingRole, setEditingRole] = useState<RoleItem | null>(null);

  const rolesQuery = useQuery({
    queryKey: ["roles", filters, pagination],
    queryFn: () =>
      listRoles({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
      }),
  });

  const createMutation = useMutation({
    mutationFn: (payload: RolePayload) => createRole(payload),
    onSuccess: () => {
      message.success("创建角色成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "创建角色失败，请检查角色编码是否重复")),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      roleId,
      payload,
    }: {
      roleId: number;
      payload: RolePayload;
    }) => updateRole(roleId, payload),
    onSuccess: (role) => {
      message.success("保存角色成功");
      setEditingRole(null);
      if (user && role.tenant_code === user.tenant_code && role.code === user.role_code) {
        updateUser({ ...user, permission_codes: role.permission_codes });
      }
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "保存角色失败")),
  });

  const roleItems = useMemo(
    () => rolesQuery.data?.items ?? [],
    [rolesQuery.data],
  );
  const adminCount = roleItems.filter((item) => item.code === "admin").length;
  const developerCount = roleItems.filter(
    (item) => item.code === "developer",
  ).length;
  const permissionCount = roleItems.reduce(
    (sum, role) => sum + role.permission_count,
    0,
  );
  const platformUnavailable =
    !connectivity.browserOnline || !connectivity.backendReachable;
  const roleDataUnavailable = rolesQuery.isError || platformUnavailable;
  const roleStatsUnavailable = roleDataUnavailable || !rolesQuery.data;
  const roleActionsUnavailable = roleStatsUnavailable;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "角色总数",
            value: rolesQuery.data?.total ?? 0,
            suffix: roleStatsUnavailable ? undefined : "个",
            formatter: roleStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "管理员角色",
            value: adminCount,
            suffix: roleStatsUnavailable ? undefined : "个",
            formatter: roleStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "开发者角色",
            value: developerCount,
            suffix: roleStatsUnavailable ? undefined : "个",
            formatter: roleStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "权限点总数",
            value: permissionCount,
            suffix: roleStatsUnavailable ? undefined : "项",
            formatter: roleStatsUnavailable ? () => "-" : undefined,
          }}
        />
      </div>

      {rolesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="角色权限列表加载失败"
          description={getRequestErrorDescription(
            rolesQuery.error,
            "当前无法获取角色权限数据，请稍后重试。",
          )}
          action={(
            <Button size="small" onClick={() => void rolesQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      <ProCard
        title="角色权限说明"
        extra={<Tag color="blue">{user?.workspace_name ?? "当前工作空间"}</Tag>}
      >
        <Typography.Text type="secondary">
          当前页面用于配置当前工作空间下管理员、开发者等角色的权限集合，支持查询、创建、编辑和权限回显。
        </Typography.Text>
      </ProCard>

      <StandardFilterCard
        title="角色筛选"
        initialValues={filters}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="角色编码 / 角色名称 / 说明"
          />
      </StandardFilterCard>

      <ProTable<RoleItem>
        rowKey="id"
        search={false}
        options={false}
        loading={rolesQuery.isLoading || rolesQuery.isFetching}
        dataSource={roleItems}
        locale={{
          emptyText: roleDataUnavailable
            ? (
                <Empty description="平台服务暂不可达，正在等待自动恢复" />
              )
            : rolesQuery.isLoading
              ? "角色权限加载中"
              : (
                <Empty
                  description="当前筛选条件下暂无角色记录"
                />
              ),
        }}
        headerTitle="角色权限列表"
        toolBarRender={() => [
          <Button
            key="create-role"
            type="primary"
            disabled={
              roleActionsUnavailable || !hasPermission(user, "role.manage")
            }
            onClick={() => setCreateVisible(true)}
          >
            新建角色
          </Button>,
        ]}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: rolesQuery.data?.total ?? 0,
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
            title: "角色编码",
            dataIndex: "code",
            width: 160,
            render: (_, record) => (
              <HorizontalText value={record.code} strong maxWidth={120} />
            ),
          },
          {
            title: "角色名称",
            dataIndex: "name",
            width: 140,
            render: (_, record) => (
              <HorizontalText value={record.name} maxWidth={100} />
            ),
          },
          {
            title: "权限说明",
            dataIndex: "description",
            width: 180,
            render: (_, record) => (
              <HorizontalText
                value={record.description || "未填写角色说明"}
                maxWidth={140}
              />
            ),
          },
          {
            title: "权限集合",
            dataIndex: "permission_codes",
            width: 280,
            render: (_, record) => (
              <div className="table-tag-list">
                {record.permission_codes.map((permissionCode) => (
                  <Tag key={permissionCode}>{permissionCode}</Tag>
                ))}
              </div>
            ),
          },
          {
            title: "权限点数",
            dataIndex: "permission_count",
            width: 100,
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
            width: 160,
            fixed: "right",
            render: (_, record) => (
              <div className="table-inline-actions">
                <Button
                  size="small"
                  type="link"
                  disabled={
                    roleActionsUnavailable ||
                    !hasPermission(user, "role.manage")
                  }
                  onClick={() => setEditingRole(record)}
                >
                  编辑权限
                </Button>
              </div>
            ),
          },
        ]}
      />

      <ModalForm<RolePayload>
        title="新建角色"
        open={createVisible}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setCreateVisible(false),
        }}
        submitter={{
          submitButtonProps: { disabled: roleActionsUnavailable },
        }}
        onFinish={async (values) => {
          if (roleActionsUnavailable) {
            message.warning("平台服务暂不可达，当前无法创建角色");
            return false;
          }

          await createMutation.mutateAsync({
            code: values.code!,
            name: values.name!,
            description: values.description,
            permission_codes: values.permission_codes as string[],
          });
          return true;
        }}
      >
        <ProFormText
          name="code"
          label="角色编码"
          rules={[{ required: true }]}
        />
        <ProFormText
          name="name"
          label="角色名称"
          rules={[{ required: true }]}
        />
        <ProFormSelect
          name="permission_codes"
          label="权限集合"
          mode="multiple"
          rules={[{ required: true, message: "请至少选择一个权限点" }]}
          options={permissionOptions}
        />
        <ProFormTextArea name="description" label="角色说明" />
      </ModalForm>

      <ModalForm<RolePayload>
        title="编辑角色权限"
        open={Boolean(editingRole)}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setEditingRole(null),
        }}
        submitter={{
          submitButtonProps: { disabled: roleActionsUnavailable },
        }}
        initialValues={
          editingRole
            ? {
                code: editingRole.code,
                name: editingRole.name,
                description: editingRole.description,
                permission_codes: editingRole.permission_codes,
              }
            : undefined
        }
        onFinish={async (values) => {
          if (!editingRole || roleActionsUnavailable) {
            if (roleActionsUnavailable) {
              message.warning("平台服务暂不可达，当前无法保存角色权限");
            }
            return false;
          }

          await updateMutation.mutateAsync({
            roleId: editingRole.id,
            payload: {
              code: values.code!,
              name: values.name!,
              description: values.description,
              permission_codes: values.permission_codes as string[],
            },
          });

          return true;
        }}
      >
        <ProFormText
          name="code"
          label="角色编码"
          rules={[{ required: true }]}
          fieldProps={{ disabled: true }}
          extra="创建后不可修改"
        />
        <ProFormText
          name="name"
          label="角色名称"
          rules={[{ required: true }]}
        />
        <ProFormSelect
          name="permission_codes"
          label="权限集合"
          mode="multiple"
          rules={[{ required: true, message: "请至少选择一个权限点" }]}
          options={permissionOptions}
        />
        <ProFormTextArea name="description" label="角色说明" />
      </ModalForm>
    </Space>
  );
}
