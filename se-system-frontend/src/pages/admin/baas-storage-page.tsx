import {
  DeleteOutlined,
  DownloadOutlined,
  UploadOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, App, Button, Empty, Space, Tag, Upload } from "antd";
import { useState, useSyncExternalStore } from "react";
import type { UploadProps } from "antd";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { hasPermission } from "../../lib/permissions";
import {
  deleteBaaSFile,
  downloadBaaSFile,
  listBaaSFiles,
  uploadBaaSFile,
} from "../../services/baas";
import { getRequestErrorDescription } from "../../lib/request";
import { useAuthStore } from "../../stores/auth-store";
import type { BaaSObjectFileItem } from "../../types/api";

interface Filters {
  keyword: string;
  category: string;
}

interface PaginationState {
  current: number;
  pageSize: number;
}

const initialFilters: Filters = {
  keyword: "",
  category: "",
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

function formatStorage(bytes: number) {
  if (bytes <= 0) {
    return "0 B";
  }
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }
  if (bytes >= 1024) {
    return `${(bytes / 1024).toFixed(2)} KB`;
  }
  return `${bytes} B`;
}

// 合同第13条：对象存储管理页需支持文件上传、下载、删除并体现单应用 50GB 存储能力。
export function BaaSStoragePage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const canManageBaaS = hasPermission(currentUser, "baas.manage");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<PaginationState>({
    current: 1,
    pageSize: 8,
  });

  const filesQuery = useQuery({
    queryKey: ["baas-files", filters, pagination],
    queryFn: () =>
      listBaaSFiles({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        category: filters.category,
      }),
    enabled: connectivity.browserOnline && connectivity.backendReachable,
  });

  const deleteMutation = useMutation({
    mutationFn: (fileId: number) => deleteBaaSFile(fileId),
    onSuccess: () => {
      message.success("删除对象存储文件成功");
      void queryClient.invalidateQueries({ queryKey: ["baas-files"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: (error) => message.error(getRequestErrorDescription(error, "删除对象存储文件失败")),
  });

  const uploadProps: UploadProps = {
    showUploadList: false,
    customRequest: async ({ file, onError, onSuccess }) => {
      try {
        await uploadBaaSFile({
          file: file as File,
          uploaded_by: currentUser?.display_name ?? currentUser?.username ?? "系统管理员",
        });
        message.success("上传对象存储文件成功");
        void queryClient.invalidateQueries({ queryKey: ["baas-files"] });
        void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
        onSuccess?.("ok");
      } catch (error) {
        message.error(getRequestErrorDescription(error, "上传对象存储文件失败"));
        onError?.(error as Error);
      }
    },
  };

  const handleDownload = async (record: BaaSObjectFileItem) => {
    try {
      const response = await downloadBaaSFile(record.id);
      const blobUrl = window.URL.createObjectURL(response.data);
      const link = document.createElement("a");
      link.href = blobUrl;
      link.download = record.file_name;
      link.click();
      window.URL.revokeObjectURL(blobUrl);
      message.success("下载对象存储文件成功");
    } catch (error) {
      message.error(getRequestErrorDescription(error, "下载对象存储文件失败"));
    }
  };

  const filesUnavailable =
    !connectivity.browserOnline ||
    !connectivity.backendReachable ||
    filesQuery.isError;
  const summary = filesUnavailable ? undefined : filesQuery.data?.summary;
  const storageUnavailable = summary?.storage_available === false;
  const storageServiceDisabled = filesQuery.isLoading || filesUnavailable || storageUnavailable || !filesQuery.data;
  const storageWriteActionsDisabled = storageServiceDisabled || !canManageBaaS;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "文件总数", value: summary?.file_count ?? "-", suffix: "个" }} />
        <StatisticCard
          statistic={{
            title: "已用容量",
            value: summary ? formatStorage(summary.used_storage_bytes) : "-",
          }}
        />
        <StatisticCard statistic={{ title: "存储上限", value: summary ? `${summary.object_storage_capacity_gb}GB` : "-" }} />
        <StatisticCard
          statistic={{
            title: "存储服务",
            value: filesUnavailable ? "状态未知" : filesQuery.isLoading ? "检查中" : summary?.storage_available ? "可用" : "异常",
            description: "MinIO",
          }}
        />
      </div>

      {filesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="对象存储文件加载失败"
          description={getRequestErrorDescription(filesQuery.error, "当前无法获取对象存储文件，请稍后重试。")}
          action={<Button onClick={() => void filesQuery.refetch()}>重试</Button>}
        />
      ) : null}

      {storageUnavailable ? (
        <Alert
          showIcon
          type="warning"
          message="MinIO 当前不可用"
          description={`${summary.storage_status_message}。文件元数据仍可查看，上传、下载和删除将在服务恢复后可用。`}
          action={<Button onClick={() => void filesQuery.refetch()}>重新检查</Button>}
        />
      ) : null}

      {!canManageBaaS ? (
        <Alert
          showIcon
          type="info"
          message="当前为只读访问"
          description="当前账号可查看和下载文件；上传、删除需要 BaaS 管理权限。"
        />
      ) : null}

      <ProCard title="当前工作空间">
        <Space size={8} wrap>
          <Tag>{currentUser?.workspace_name ?? "未选择工作空间"}</Tag>
          {currentUser?.tenant_code ? <Tag color="blue">租户：{currentUser.tenant_code}</Tag> : null}
          <Tag color="green">文件上传、下载、删除均按当前工作空间隔离</Tag>
        </Space>
      </ProCard>

      <StandardFilterCard
        title="文件筛选"
        onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              category: values.category ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
        }}
      >
          <ProFormText name="keyword" label="关键字" placeholder="文件名称 / 上传人" />
          <ProFormSelect
            name="category"
            label="文件类型"
            valueEnum={{
              image: "图片",
              video: "视频",
              audio: "音频",
              document: "文档",
              asset: "其他资产",
            }}
            fieldProps={{ allowClear: true }}
          />
      </StandardFilterCard>

      <ProCard
        title="对象存储文件列表"
        extra={
          <Upload {...uploadProps} disabled={storageWriteActionsDisabled}>
            <Button type="primary" icon={<UploadOutlined />} disabled={storageWriteActionsDisabled}>
              上传文件
            </Button>
          </Upload>
        }
      >
        <ProTable<BaaSObjectFileItem>
          rowKey="id"
          search={false}
          options={false}
          dataSource={filesUnavailable ? [] : filesQuery.data?.items ?? []}
          loading={filesQuery.isLoading}
          locale={{
            emptyText: filesUnavailable
                ? <Empty description="平台服务暂不可达，正在等待自动恢复" />
                : filesQuery.isLoading
                  ? "对象存储文件加载中"
                : <Empty description="当前工作空间暂无对象存储文件" />,
          }}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: filesUnavailable ? 0 : filesQuery.data?.total ?? 0,
            position: ["bottomRight"],
            onChange: (page, pageSize) => setPagination({ current: page, pageSize }),
          }}
          scroll={{ x: "max-content" }}
          columns={[
            {
              title: "文件名称",
              dataIndex: "file_name",
              width: 220,
              render: (_, record) => <HorizontalText value={record.file_name} strong maxWidth={200} />,
            },
            {
              title: "存储桶",
              dataIndex: "bucket_name",
              width: 160,
              render: (_, record) => <HorizontalText value={record.bucket_name} maxWidth={140} />,
            },
            {
              title: "工作空间",
              dataIndex: "tenant_code",
              width: 150,
              render: (_, record) => <HorizontalText value={record.tenant_code} maxWidth={130} />,
            },
            {
              title: "文件类型",
              dataIndex: "category",
              width: 120,
              render: (_, record) => <Tag>{record.category}</Tag>,
            },
            {
              title: "大小",
              dataIndex: "size_bytes",
              width: 110,
              render: (_, record) => formatStorage(record.size_bytes),
            },
            {
              title: "上传人",
              dataIndex: "uploaded_by",
              width: 150,
              render: (_, record) => <HorizontalText value={record.uploaded_by} maxWidth={120} />,
            },
            {
              title: "上传时间",
              dataIndex: "created_at",
              width: 160,
              render: (_, record) => formatDateTime(record.created_at),
            },
            {
              title: "操作",
              key: "option",
              width: 170,
              fixed: "right",
              render: (_, record) => (
                <Space size={12}>
                  <Button
                    type="link"
                    icon={<DownloadOutlined />}
                    disabled={storageServiceDisabled}
                    onClick={() => void handleDownload(record)}
                  >
                    下载
                  </Button>
                  <Button
                    type="link"
                    danger
                    icon={<DeleteOutlined />}
                    disabled={storageWriteActionsDisabled}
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
    </Space>
  );
}
