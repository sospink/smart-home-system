import {
  ProCard,
  ProTable,
  ProFormSelect,
  ProFormText,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Empty, Space, Tag, Typography } from "antd";
import { useMemo, useState } from "react";

import { listAuditLogs } from "../../services/audit";
import type { AuditLogItem } from "../../types/api";

interface AuditFilters {
  keyword: string;
  action: string;
  result: string;
}

const initialFilters: AuditFilters = {
  keyword: "",
  action: "",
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
  const [filters, setFilters] = useState(initialFilters);

  const auditQuery = useQuery({
    queryKey: ["audit-logs"],
    queryFn: listAuditLogs,
  });

  const filteredLogs = useMemo(() => {
    return (auditQuery.data ?? []).filter((item) => {
      const keyword = filters.keyword.trim().toLowerCase();
      const matchesKeyword =
        !keyword ||
        item.username.toLowerCase().includes(keyword) ||
        item.action.toLowerCase().includes(keyword) ||
        item.resource.toLowerCase().includes(keyword) ||
        item.path.toLowerCase().includes(keyword);

      const matchesAction = !filters.action || item.action === filters.action;
      const matchesResult =
        !filters.result ||
        (filters.result === "success"
          ? item.status_code >= 200 && item.status_code < 300
          : item.status_code >= 400);

      return matchesKeyword && matchesAction && matchesResult;
    });
  }, [auditQuery.data, filters]);

  const successCount = filteredLogs.filter(
    (item) => item.status_code >= 200 && item.status_code < 300,
  ).length;
  const failedCount = filteredLogs.filter((item) => item.status_code >= 400).length;

  const actionOptions = Array.from(
    new Set((auditQuery.data ?? []).map((item) => item.action)),
  ).map((action) => ({
    label: action,
    value: action,
  }));

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{ title: "日志总数", value: filteredLogs.length, suffix: "条" }}
        />
        <StatisticCard
          statistic={{ title: "成功操作", value: successCount, suffix: "条" }}
        />
        <StatisticCard
          statistic={{ title: "失败操作", value: failedCount, suffix: "条" }}
        />
        <StatisticCard
          statistic={{
            title: "审计能力",
            value: "已启用",
            description: "关键操作留痕与审计追踪",
          }}
        />
      </div>

      {auditQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="审计日志加载失败"
          description="当前无法获取审计日志，请稍后刷新后重试。"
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
          initialValues={initialFilters}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              action: values.action ?? "",
              result: values.result ?? "",
            });
            return true;
          }}
        >
          <ProFormText name="keyword" label="关键字" placeholder="用户 / 动作 / 资源 / 路径" />
          <ProFormSelect name="action" label="操作类型" options={actionOptions} />
          <ProFormSelect
            name="result"
            label="结果"
            options={[
              { label: "成功", value: "success" },
              { label: "失败", value: "failed" },
            ]}
          />
        </QueryFilter>
      </ProCard>

      <ProTable<AuditLogItem>
        rowKey="id"
        search={false}
        loading={auditQuery.isLoading}
        dataSource={filteredLogs}
        locale={{
          emptyText: (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description="当前筛选条件下暂无审计日志"
            />
          ),
        }}
        pagination={{
          pageSize: 8,
          showSizeChanger: false,
        }}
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
              <Space size={8} wrap>
                <Tag bordered={false} color="blue">
                  {record.method}
                </Tag>
                <Typography.Text code>{record.path}</Typography.Text>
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
            render: (_, record) => record.detail || "-",
          },
        ]}
      />
    </Space>
  );
}
