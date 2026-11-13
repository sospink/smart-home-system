import {
  ModalForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Button,
  Empty,
  Popconfirm,
  Space,
  Switch,
  Tag,
  Typography,
  message,
} from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";

import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import {
  createUser,
  deleteUser,
  importUsers,
  listUsers,
  resetUserPassword,
  updateUserStatus,
} from "../../services/users";
import { hasPermission } from "../../lib/permissions";
import { listRoles } from "../../services/roles";
import { useAuthStore } from "../../stores/auth-store";
import type {
  BatchImportUserPayload,
  CreateUserPayload,
  UserListItem,
} from "../../types/api";

interface UserFilters {
  keyword: string;
  roleCode: string;
  status: string;
}

interface UserPagination {
  current: number;
  pageSize: number;
}

interface BatchImportFormValues {
  rows: string;
}

const initialFilters: UserFilters = {
  keyword: "",
  roleCode: "",
  status: "",
};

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

function parseBatchImportRows(rows: string): BatchImportUserPayload[] {
  const lines = rows
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

  if (lines.length === 0) {
    throw new Error("请至少输入一条导入记录");
  }
  if (lines.length > 100) {
    throw new Error("单次最多导入 100 条开发者账号");
  }

  const usernames = new Map<string, number>();
  return lines.map((line, index) => {
    const rowNumber = index + 1;
    const parts = line.split(",").map((item) => item.trim());
    if (parts.length !== 5) {
      throw new Error(`第 ${rowNumber} 行应包含 5 列`);
    }

    const [username, displayName, email, roleCode, password] = parts;
    if (!username || !displayName || !password) {
      throw new Error(`第 ${rowNumber} 行账号、姓名和初始密码不能为空`);
    }
    if (password.length < 8) {
      throw new Error(`第 ${rowNumber} 行初始密码至少 8 位`);
    }
    if (roleCode && roleCode.toLowerCase() !== "developer") {
      throw new Error(`第 ${rowNumber} 行仅允许导入开发者账号`);
    }

    const normalizedUsername = username.toLowerCase();
    const previousRow = usernames.get(normalizedUsername);
    if (previousRow) {
      throw new Error(`第 ${rowNumber} 行账号与第 ${previousRow} 行重复`);
    }
    usernames.set(normalizedUsername, rowNumber);

    return {
      username,
      display_name: displayName,
      email,
      role_code: "developer",
      password,
    };
  });
}

// 合同第53、54、55条：用户与权限管理页必须具备真实账号管理与批量导入闭环。
export function UserListPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const canManageUsers = hasPermission(user, "user.manage");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<UserPagination>({
    current: 1,
    pageSize: 8,
  });
  const [createVisible, setCreateVisible] = useState(false);
  const [batchVisible, setBatchVisible] = useState(false);
  const [resetTarget, setResetTarget] = useState<UserListItem | null>(null);

  const usersQuery = useQuery({
    queryKey: ["users", filters, pagination],
    queryFn: () =>
      listUsers({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        roleCode: filters.roleCode,
        status: filters.status,
      }),
    enabled: canManageUsers,
  });

  const rolesQuery = useQuery({
    queryKey: ["roles", "user-form-options"],
    queryFn: () =>
      listRoles({
        page: 1,
        pageSize: 100,
      }),
    enabled: canManageUsers,
  });

  const createMutation = useMutation({
    mutationFn: (payload: CreateUserPayload) => createUser(payload),
    onSuccess: () => {
      message.success("创建用户成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (error) =>
      message.error(
        getRequestErrorDescription(error, "创建用户失败，请检查账号是否重复"),
      ),
  });

  const batchImportMutation = useMutation({
    mutationFn: (users: BatchImportUserPayload[]) => importUsers({ users }),
  });

  const statusMutation = useMutation({
    mutationFn: ({
      userId,
      status,
    }: {
      userId: number;
      status: "active" | "disabled";
    }) => updateUserStatus(userId, status),
    onSuccess: () => {
      message.success("更新用户状态成功");
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "更新用户状态失败")),
  });

  const deleteMutation = useMutation({
    mutationFn: (userId: number) => deleteUser(userId),
    onSuccess: () => {
      message.success("删除用户成功");
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "删除用户失败")),
  });

  const resetPasswordMutation = useMutation({
    mutationFn: ({
      userId,
      newPassword,
    }: {
      userId: number;
      newPassword: string;
    }) => resetUserPassword(userId, { new_password: newPassword }),
    onSuccess: () => {
      message.success("重置密码成功");
      setResetTarget(null);
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "重置密码失败")),
  });

  const filteredUsers = useMemo(
    () => usersQuery.data?.items ?? [],
    [usersQuery.data],
  );
  const platformUnavailable =
    !connectivity.browserOnline || !connectivity.backendReachable;
  const userDataUnavailable =
    canManageUsers && (usersQuery.isError || platformUnavailable);
  const userStatsUnavailable =
    canManageUsers && (userDataUnavailable || !usersQuery.data);
  const userActionsUnavailable =
    !canManageUsers || userStatsUnavailable;
  const roleOptionsUnavailable =
    rolesQuery.isError || platformUnavailable || !rolesQuery.data;
  const createUnavailable =
    userActionsUnavailable || roleOptionsUnavailable;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "用户总数",
            value: canManageUsers ? usersQuery.data?.total ?? 0 : "-",
            suffix: canManageUsers && !userStatsUnavailable ? "人" : undefined,
            formatter: userStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "启用账号",
            value: canManageUsers ? usersQuery.data?.active_count ?? 0 : "-",
            suffix: canManageUsers && !userStatsUnavailable ? "人" : undefined,
            formatter: userStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "停用账号",
            value: canManageUsers ? usersQuery.data?.disabled_count ?? 0 : "-",
            suffix: canManageUsers && !userStatsUnavailable ? "人" : undefined,
            formatter: userStatsUnavailable ? () => "-" : undefined,
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前工作空间",
            value: user?.workspace_name ?? "未选择",
          }}
        />
      </div>

      {!canManageUsers ? (
        <Alert
          showIcon
          type="info"
          message="当前账号无用户管理权限"
          description="用户账号数据仅向具备用户管理权限的角色开放。"
        />
      ) : usersQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="用户账号列表加载失败"
          description={getRequestErrorDescription(
            usersQuery.error,
            "当前无法获取用户账号数据，请稍后重试。",
          )}
          action={(
            <Button size="small" onClick={() => void usersQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      {canManageUsers && rolesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="角色候选加载失败"
          description={getRequestErrorDescription(
            rolesQuery.error,
            "当前无法获取可分配角色，新增用户暂不可用。",
          )}
          action={(
            <Button size="small" onClick={() => void rolesQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      {canManageUsers ? <>
      <StandardFilterCard
        title="用户筛选"
        initialValues={initialFilters}
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              roleCode: values.roleCode ?? "",
              status: values.status ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="账号 / 姓名 / 邮箱"
          />
          <ProFormSelect
            name="roleCode"
            label="角色"
            options={(rolesQuery.data?.items ?? []).map((item) => ({
              label: item.name,
              value: item.code,
            }))}
          />
          <ProFormSelect
            name="status"
            label="状态"
            options={[
              { label: "启用", value: "active" },
              { label: "停用", value: "disabled" },
            ]}
          />
      </StandardFilterCard>

      <ProTable<UserListItem>
        rowKey="id"
        search={false}
        options={false}
        loading={usersQuery.isLoading || usersQuery.isFetching}
        dataSource={userDataUnavailable ? [] : filteredUsers}
        locale={{
          emptyText: userDataUnavailable
            ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
            : usersQuery.isLoading
              ? "用户账号加载中"
              : <Empty description="当前筛选条件下暂无用户账号" />,
        }}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        toolBarRender={() => [
          <Button key="reload" onClick={() => void usersQuery.refetch()}>
            刷新数据
          </Button>,
          <Button
            key="batch"
            disabled={userActionsUnavailable}
            onClick={() => setBatchVisible(true)}
          >
            批量导入
          </Button>,
          <Button
            key="create"
            type="primary"
            disabled={createUnavailable}
            onClick={() => setCreateVisible(true)}
          >
            新增用户
          </Button>,
        ]}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: usersQuery.data?.total ?? 0,
          position: ["bottomRight"],
          showSizeChanger: true,
          onChange: (current, pageSize) => {
            setPagination({
              current,
              pageSize,
            });
          },
        }}
        columns={[
          {
            title: "账号",
            dataIndex: "username",
            width: 140,
          },
          {
            title: "姓名",
            dataIndex: "display_name",
            width: 160,
          },
          {
            title: "邮箱",
            dataIndex: "email",
            width: 220,
            render: (_, record) => record.email || "-",
          },
          {
            title: "角色",
            dataIndex: "role_code",
            width: 120,
            render: (_, record) =>
              record.role_code === "admin" ? (
                <Tag color="processing">管理员</Tag>
              ) : (
                <Tag color="default">开发者</Tag>
              ),
          },
          {
            title: "工作空间",
            dataIndex: "tenant_code",
            width: 160,
            render: (_, record) => <Tag>{record.tenant_code}</Tag>,
          },
          {
            title: "状态",
            dataIndex: "status",
            width: 150,
            render: (_, record) => (
              <Switch
                checked={record.status === "active"}
                checkedChildren="启用"
                unCheckedChildren="停用"
                disabled={userActionsUnavailable || record.id === user?.id}
                loading={statusMutation.isPending}
                onChange={(checked) =>
                  statusMutation.mutate({
                    userId: record.id,
                    status: checked ? "active" : "disabled",
                  })
                }
              />
            ),
          },
          {
            title: "最近更新",
            dataIndex: "updated_at",
            width: 180,
            render: (_, record) => formatDateTime(record.updated_at),
          },
          {
            title: "操作",
            valueType: "option",
            width: 240,
            fixed: "right",
            render: (_, record) => [
              <Typography.Link
                key="toggle"
                disabled={userActionsUnavailable || record.id === user?.id}
                onClick={() =>
                  statusMutation.mutate({
                    userId: record.id,
                    status: record.status === "active" ? "disabled" : "active",
                  })
                }
              >
                {record.status === "active" ? "停用" : "启用"}
              </Typography.Link>,
              <Typography.Link
                key="reset"
                disabled={userActionsUnavailable}
                onClick={() => setResetTarget(record)}
              >
                重置密码
              </Typography.Link>,
              <Popconfirm
                key="delete"
                title="确定删除该用户吗？"
                disabled={userActionsUnavailable || record.id === user?.id}
                onConfirm={() => deleteMutation.mutate(record.id)}
              >
                <Typography.Link
                  type="danger"
                  disabled={userActionsUnavailable || record.id === user?.id}
                >
                  删除
                </Typography.Link>
              </Popconfirm>,
            ],
          },
        ]}
      />

      </> : null}

      <ModalForm<CreateUserPayload>
        title="新增用户"
        open={createVisible}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setCreateVisible(false),
        }}
        onOpenChange={setCreateVisible}
        submitter={{
          submitButtonProps: {
            loading: createMutation.isPending,
            disabled: createUnavailable,
          },
        }}
        onFinish={async (values) => {
          if (createUnavailable) {
            message.warning("用户或角色数据尚未就绪，当前无法新增用户");
            return false;
          }

          await createMutation.mutateAsync(values);
          return true;
        }}
      >
        <ProFormText
          name="username"
          label="登录账号"
          rules={[{ required: true, message: "请输入登录账号" }]}
        />
        <ProFormText
          name="display_name"
          label="姓名"
          rules={[{ required: true, message: "请输入姓名" }]}
        />
        <ProFormText name="email" label="邮箱" />
        <ProFormText.Password
          name="password"
          label="初始密码"
          rules={[
            { required: true, message: "请输入初始密码" },
            { min: 8, message: "密码至少 8 位" },
          ]}
        />
        <ProFormSelect
          name="role_code"
          label="角色"
          rules={[{ required: true, message: "请选择角色" }]}
          options={(rolesQuery.data?.items ?? []).map((item) => ({
            label: item.name,
            value: item.code,
          }))}
          disabled={roleOptionsUnavailable}
          fieldProps={{
            loading: rolesQuery.isLoading || rolesQuery.isFetching,
          }}
        />
      </ModalForm>

      <ModalForm<BatchImportFormValues>
        title="批量导入用户"
        open={batchVisible}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setBatchVisible(false),
        }}
        onOpenChange={setBatchVisible}
        submitter={{
          submitButtonProps: {
            loading: batchImportMutation.isPending,
            disabled: userActionsUnavailable,
          },
        }}
        onFinish={async (values) => {
          if (userActionsUnavailable) {
            message.warning("平台服务暂不可达，当前无法批量导入用户");
            return false;
          }

          let payloads: BatchImportUserPayload[];
          try {
            payloads = parseBatchImportRows(values.rows);
          } catch (error) {
            message.warning(
              error instanceof Error ? error.message : "导入内容格式非法",
            );
            return false;
          }

          try {
            const result = await batchImportMutation.mutateAsync(payloads);
            message.success(`批量导入成功，共 ${result.created_count} 条`);
          } catch (error) {
            message.error(
              getRequestErrorDescription(error, "批量导入用户失败"),
            );
            return false;
          }

          setBatchVisible(false);
          void queryClient.invalidateQueries({ queryKey: ["users"] });
          return true;
        }}
      >
        <ProFormTextArea
          name="rows"
          label="导入内容"
          fieldProps={{
            rows: 8,
          }}
          extra="每行一条，格式：账号,姓名,邮箱,角色编码,初始密码"
          rules={[{ required: true, message: "请输入导入内容" }]}
        />
      </ModalForm>

      <ModalForm<{ new_password: string }>
        title={
          resetTarget ? `重置密码：${resetTarget.display_name}` : "重置密码"
        }
        open={Boolean(resetTarget)}
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => setResetTarget(null),
        }}
        onOpenChange={(open) => {
          if (!open) {
            setResetTarget(null);
          }
        }}
        submitter={{
          submitButtonProps: {
            loading: resetPasswordMutation.isPending,
            disabled: userActionsUnavailable,
          },
        }}
        onFinish={async (values) => {
          if (!resetTarget || userActionsUnavailable) {
            if (userActionsUnavailable) {
              message.warning("平台服务暂不可达，当前无法重置密码");
            }
            return false;
          }

          await resetPasswordMutation.mutateAsync({
            userId: resetTarget.id,
            newPassword: values.new_password,
          });
          return true;
        }}
      >
        <ProFormText.Password
          name="new_password"
          label="新密码"
          rules={[
            { required: true, message: "请输入新密码" },
            { min: 8, message: "密码至少 8 位" },
          ]}
        />
      </ModalForm>
    </Space>
  );
}
