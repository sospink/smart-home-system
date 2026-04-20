import {
  ModalForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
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
import { useMemo, useState } from "react";

import {
  createUser,
  deleteUser,
  listUsers,
  resetUserPassword,
  updateUserStatus,
} from "../../services/users";
import { hasPermission } from "../../lib/permissions";
import { listRoles } from "../../services/roles";
import { useAuthStore } from "../../stores/auth-store";
import type { CreateUserPayload, UserListItem } from "../../types/api";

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

function parseBatchImportRows(rows: string): CreateUserPayload[] {
  return rows
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line) => {
      const parts = line.split(",").map((item) => item.trim());
      const [username, displayName, email, roleCode, password] = parts;

      return {
        username,
        display_name: displayName,
        email,
        role_code: roleCode || "developer",
        password,
      };
    });
}

// 合同第53、54条：用户与权限管理页必须具备可演示的账号管理闭环。
export function UserListPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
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
  });

  const rolesQuery = useQuery({
    queryKey: ["roles", "user-form-options"],
    queryFn: () =>
      listRoles({
        page: 1,
        pageSize: 100,
      }),
  });

  const createMutation = useMutation({
    mutationFn: (payload: CreateUserPayload) => createUser(payload),
    onSuccess: () => {
      message.success("创建用户成功");
      setCreateVisible(false);
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: () => message.error("创建用户失败，请检查参数是否重复"),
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
    onError: () => message.error("更新用户状态失败"),
  });

  const deleteMutation = useMutation({
    mutationFn: (userId: number) => deleteUser(userId),
    onSuccess: () => {
      message.success("删除用户成功");
      void queryClient.invalidateQueries({ queryKey: ["users"] });
    },
    onError: () => message.error("删除用户失败"),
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
    onError: () => message.error("重置密码失败"),
  });

  const filteredUsers = useMemo(
    () => usersQuery.data?.items ?? [],
    [usersQuery.data],
  );

  const activeCount = filteredUsers.filter(
    (user) => user.status === "active",
  ).length;
  const disabledCount = filteredUsers.filter(
    (user) => user.status === "disabled",
  ).length;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "用户总数",
            value: usersQuery.data?.total ?? 0,
            suffix: "人",
          }}
        />
        <StatisticCard
          statistic={{ title: "启用账号", value: activeCount, suffix: "人" }}
        />
        <StatisticCard
          statistic={{ title: "停用账号", value: disabledCount, suffix: "人" }}
        />
        <StatisticCard
          statistic={{
            title: "当前工作空间",
            value: user?.workspace_name ?? "未选择",
          }}
        />
      </div>

      {usersQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="用户账号列表加载失败"
          description="当前无法获取用户账号数据，请稍后刷新重试。"
        />
      ) : null}

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{
            searchConfig: {
              submitText: "应用筛选",
              resetText: "重置条件",
            },
          }}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              roleCode: values.roleCode ?? "",
              status: values.status ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
          }}
          initialValues={initialFilters}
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
        </QueryFilter>
      </ProCard>

      <ProTable<UserListItem>
        rowKey="id"
        search={false}
        loading={usersQuery.isLoading}
        dataSource={filteredUsers}
        locale={{
          emptyText: usersQuery.isLoading ? "用户账号加载中" : <Empty description="当前筛选条件下暂无用户账号" />,
        }}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        toolBarRender={() => [
          <Button key="reload" onClick={() => void usersQuery.refetch()}>
            刷新数据
          </Button>,
          <Button
            key="batch"
            disabled={!hasPermission(user, "user.manage")}
            onClick={() => setBatchVisible(true)}
          >
            批量导入
          </Button>,
          <Button
            key="create"
            type="primary"
            disabled={!hasPermission(user, "user.manage")}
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
                disabled={!hasPermission(user, "user.manage")}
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
                disabled={!hasPermission(user, "user.manage")}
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
                disabled={!hasPermission(user, "user.manage")}
                onClick={() => setResetTarget(record)}
              >
                重置密码
              </Typography.Link>,
              <Popconfirm
                key="delete"
                title="确定删除该用户吗？"
                disabled={!hasPermission(user, "user.manage")}
                onConfirm={() => deleteMutation.mutate(record.id)}
              >
                <Typography.Link type="danger">删除</Typography.Link>
              </Popconfirm>,
            ],
          },
        ]}
      />

      <ModalForm<CreateUserPayload>
        title="新增用户"
        open={createVisible}
        modalProps={{
          destroyOnClose: true,
          onCancel: () => setCreateVisible(false),
        }}
        onOpenChange={setCreateVisible}
        submitter={{
          submitButtonProps: {
            loading: createMutation.isPending,
          },
        }}
        onFinish={async (values) => {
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
        />
      </ModalForm>

      <ModalForm<BatchImportFormValues>
        title="批量导入用户"
        open={batchVisible}
        modalProps={{
          destroyOnClose: true,
          onCancel: () => setBatchVisible(false),
        }}
        onOpenChange={setBatchVisible}
        submitter={{
          submitButtonProps: {
            loading: createMutation.isPending,
          },
        }}
        onFinish={async (values) => {
          const payloads = parseBatchImportRows(values.rows);
          if (payloads.length === 0) {
            message.warning("请至少输入一条导入记录");
            return false;
          }

          const failedRows: number[] = [];
          for (let index = 0; index < payloads.length; index += 1) {
            const payload = payloads[index];
            try {
              await createUser(payload);
            } catch {
              failedRows.push(index + 1);
            }
          }

          if (failedRows.length > 0) {
            message.warning(`部分导入失败，失败行号：${failedRows.join("、")}`);
          } else {
            message.success(`批量导入成功，共 ${payloads.length} 条`);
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
          destroyOnClose: true,
          onCancel: () => setResetTarget(null),
        }}
        onOpenChange={(open) => {
          if (!open) {
            setResetTarget(null);
          }
        }}
        initialValues={{
          new_password: "Change@2026",
        }}
        submitter={{
          submitButtonProps: {
            loading: resetPasswordMutation.isPending,
          },
        }}
        onFinish={async (values) => {
          if (!resetTarget) {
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
