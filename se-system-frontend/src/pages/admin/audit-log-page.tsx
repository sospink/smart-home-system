import {
  ProFormDateTimeRangePicker,
  ProTable,
  ProFormSelect,
  ProFormText,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Descriptions, Drawer, Empty, Space, Tag, Typography } from "antd";
import { useState, useSyncExternalStore } from "react";

import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import { listAuditLogs } from "../../services/audit";
import { useAuthStore } from "../../stores/auth-store";
import type { AuditLogItem } from "../../types/api";

interface AuditFilters {
  keyword: string;
  username: string;
  action: string;
  resource: string;
  result: string;
  time_range?: Array<{ toDate: () => Date }>;
  startAt?: string;
  endAt?: string;
}

interface AuditPagination {
  current: number;
  pageSize: number;
}

const initialFilters: AuditFilters = {
  keyword: "",
  username: "",
  action: "",
  resource: "",
  result: "",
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
    second: "2-digit",
  }).format(new Date(value));
}

// 合同第57条：操作审计日志页需支持按用户、动作和结果查看关键留痕。
export function AuditLogPage() {
  const user = useAuthStore((state) => state.user);
  const canViewAudit = hasPermission(user, "audit.view");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<AuditPagination>({ current: 1, pageSize: 10 });
  const [selectedLog, setSelectedLog] = useState<AuditLogItem | null>(null);

  const auditQuery = useQuery({
    queryKey: ["audit-logs", filters, pagination],
    queryFn: () => listAuditLogs({
      page: pagination.current,
      pageSize: pagination.pageSize,
      keyword: filters.keyword,
      username: filters.username,
      action: filters.action,
      resource: filters.resource,
      result: filters.result as "success" | "failed" | "",
      startAt: filters.startAt,
      endAt: filters.endAt,
    }),
    enabled: canViewAudit,
  });

  const items = auditQuery.data?.items ?? [];
  const actionOptions = (auditQuery.data?.action_options ?? []).map((action) => ({
    label: action,
    value: action,
  }));
  const platformUnavailable =
    !connectivity.browserOnline || !connectivity.backendReachable;
  const auditDataUnavailable =
    canViewAudit && (auditQuery.isError || platformUnavailable);
  const auditStatsUnavailable =
    canViewAudit && (auditDataUnavailable || !auditQuery.data);
  const auditCapability = !canViewAudit
    ? "无权限"
    : auditStatsUnavailable
      ? "状态未知"
      : "已启用";

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{ title: "日志总数", value: canViewAudit ? auditQuery.data?.total ?? 0 : "-", suffix: canViewAudit && !auditStatsUnavailable ? "条" : undefined, formatter: auditStatsUnavailable ? () => "-" : undefined }}
        />
        <StatisticCard
          statistic={{ title: "成功操作", value: canViewAudit ? auditQuery.data?.success_count ?? 0 : "-", suffix: canViewAudit && !auditStatsUnavailable ? "条" : undefined, formatter: auditStatsUnavailable ? () => "-" : undefined }}
        />
        <StatisticCard
          statistic={{ title: "失败操作", value: canViewAudit ? auditQuery.data?.failed_count ?? 0 : "-", suffix: canViewAudit && !auditStatsUnavailable ? "条" : undefined, formatter: auditStatsUnavailable ? () => "-" : undefined }}
        />
        <StatisticCard
          statistic={{
            title: "审计能力",
            value: auditCapability,
            description: !canViewAudit ? "当前角色不可查看审计记录" : auditStatsUnavailable ? "平台状态恢复后自动重新确认" : "关键操作留痕与审计追踪",
          }}
        />
      </div>

      {!canViewAudit ? (
        <Alert
          showIcon
          type="info"
          message="当前账号无审计查看权限"
          description="操作审计日志仅向具备审计查看权限的角色开放。"
        />
      ) : auditQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="审计日志加载失败"
          description={getRequestErrorDescription(auditQuery.error, "当前无法获取审计日志，请稍后刷新后重试。")}
          action={(
            <Button size="small" onClick={() => void auditQuery.refetch()}>
              重新加载
            </Button>
          )}
        />
      ) : null}

      {canViewAudit ? <>
      <StandardFilterCard
        title="审计筛选"
        initialValues={initialFilters}
        onReset={async () => {
          setFilters(initialFilters);
          setPagination((current) => ({ ...current, current: 1 }));
          return true;
        }}
        onFinish={async (values) => {
            const rangeValue = values.time_range as { toDate: () => Date }[] | undefined;
            setFilters({
              keyword: values.keyword ?? "",
              username: values.username ?? "",
              action: values.action ?? "",
              resource: values.resource ?? "",
              result: values.result ?? "",
              startAt: rangeValue?.[0]?.toDate().toISOString(),
              endAt: rangeValue?.[1]?.toDate().toISOString(),
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
        }}
      >
        <ProFormText name="keyword" label="关键字" placeholder="动作 / 资源 / 路径 / 摘要" />
        <ProFormText name="username" label="操作人" placeholder="输入账号" />
        <ProFormSelect name="action" label="操作类型" fieldProps={{ allowClear: true }} options={actionOptions} />
        <ProFormText name="resource" label="资源" placeholder="输入资源名称" />
        <ProFormSelect
          name="result"
          label="结果"
          fieldProps={{ allowClear: true }}
          options={[
            { label: "成功", value: "success" },
            { label: "失败", value: "failed" },
          ]}
        />
        <ProFormDateTimeRangePicker name="time_range" label="时间范围" />
      </StandardFilterCard>

      <ProTable<AuditLogItem>
        rowKey="id"
        search={false}
        options={false}
        loading={auditQuery.isLoading || auditQuery.isFetching}
        dataSource={auditDataUnavailable ? [] : items}
        locale={{
          emptyText: (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={auditDataUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "当前筛选条件下暂无审计日志"}
            />
          ),
        }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: auditQuery.data?.total ?? 0,
          position: ["bottomRight"],
          showSizeChanger: true,
          onChange: (current, pageSize) => setPagination({ current, pageSize }),
        }}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        columns={[
          {
            title: "操作时间",
            dataIndex: "created_at",
            width: 190,
            render: (_, record) => formatDateTime(record.created_at),
          },
          {
            title: "操作人",
            dataIndex: "username",
            width: 140,
          },
          {
            title: "角色",
            dataIndex: "role_code",
            width: 120,
            render: (_, record) => (
              <Tag color={record.role_code === "admin" ? "processing" : "default"}>
                {record.role_code === "admin" ? "管理员" : record.role_code}
              </Tag>
            ),
          },
          {
            title: "动作",
            dataIndex: "action",
            width: 180,
          },
          {
            title: "资源",
            dataIndex: "resource",
            width: 140,
          },
          {
            title: "请求",
            dataIndex: "path",
            width: 220,
            render: (_, record) => (
              <Space size={8}>
                <Tag bordered={false} color="blue">
                  {record.method}
                </Tag>
                <Typography.Text code ellipsis={{ tooltip: record.path }} style={{ maxWidth: 260 }}>
                  {record.path}
                </Typography.Text>
              </Space>
            ),
          },
          {
            title: "结果",
            dataIndex: "status_code",
            width: 120,
            render: (_, record) => (
              <Tag color={record.status_code >= 200 && record.status_code < 300 ? "success" : "error"}>
                {record.status_code}
              </Tag>
            ),
          },
          {
            title: "摘要",
            dataIndex: "detail",
            width: 260,
            ellipsis: true,
            render: (_, record) => (
              <Typography.Text ellipsis={{ tooltip: record.detail || "-" }} style={{ maxWidth: 240 }}>
                {record.detail || "-"}
              </Typography.Text>
            ),
          },
          {
            title: "操作",
            valueType: "option",
            width: 88,
            fixed: "right",
            render: (_, record) => [
              <Button key="detail" type="link" size="small" onClick={() => setSelectedLog(record)}>
                查看详情
              </Button>,
            ],
          },
        ]}
      />

      </> : null}

      <Drawer
        open={Boolean(selectedLog)}
        width={720}
        title="审计日志详情"
        onClose={() => setSelectedLog(null)}
      >
        {selectedLog ? (
          <Descriptions
            column={1}
            bordered
            items={[
              { key: "created_at", label: "操作时间", children: formatDateTime(selectedLog.created_at) },
              { key: "username", label: "操作人", children: selectedLog.username || "匿名用户" },
              { key: "role_code", label: "角色", children: selectedLog.role_code || "-" },
              { key: "tenant_code", label: "工作空间", children: selectedLog.tenant_code },
              { key: "action", label: "操作类型", children: selectedLog.action },
              { key: "resource", label: "资源", children: selectedLog.resource },
              {
                key: "request",
                label: "请求",
                children: (
                  <Space size={8}>
                    <Tag color="blue">{selectedLog.method}</Tag>
                    <Typography.Text code copyable>{selectedLog.path}</Typography.Text>
                  </Space>
                ),
              },
              {
                key: "status_code",
                label: "状态码",
                children: <Tag color={selectedLog.status_code >= 200 && selectedLog.status_code < 300 ? "success" : "error"}>{selectedLog.status_code}</Tag>,
              },
              { key: "client_ip", label: "客户端 IP", children: selectedLog.client_ip || "-" },
              { key: "user_agent", label: "客户端", children: selectedLog.user_agent || "-" },
              { key: "detail", label: "摘要", children: selectedLog.detail || "-" },
            ]}
          />
        ) : null}
      </Drawer>
    </Space>
  );
}
