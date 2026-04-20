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
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { App, Button, Space, Tag, Upload } from "antd";
import { useState } from "react";
import type { UploadProps } from "antd";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  deleteBaaSFile,
  downloadBaaSFile,
  listBaaSFiles,
  uploadBaaSFile,
} from "../../services/baas";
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
  });

  const deleteMutation = useMutation({
    mutationFn: (fileId: number) => deleteBaaSFile(fileId),
    onSuccess: () => {
      message.success("删除对象存储文件成功");
      void queryClient.invalidateQueries({ queryKey: ["baas-files"] });
      void queryClient.invalidateQueries({ queryKey: ["baas-summary"] });
    },
    onError: () => message.error("删除对象存储文件失败"),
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
        message.error("上传对象存储文件失败");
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
    } catch {
      message.error("下载对象存储文件失败");
    }
  };

  const summary = filesQuery.data?.summary;

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "文件总数", value: summary?.file_count ?? 0, suffix: "个" }} />
        <StatisticCard
          statistic={{
            title: "已用容量",
            value: formatStorage(summary?.used_storage_bytes ?? 0),
          }}
        />
        <StatisticCard statistic={{ title: "存储上限", value: `${summary?.object_storage_capacity_gb ?? 50}GB` }} />
        <StatisticCard
          statistic={{
            title: "支持文件类型",
            value: "图片 / 音视频 / 文档",
          }}
        />
      </div>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{ searchConfig: { submitText: "文件筛选", resetText: "重置条件" } }}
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
        </QueryFilter>
      </ProCard>

      <ProCard
        title="对象存储文件列表"
        extra={
          <Upload {...uploadProps}>
            <Button type="primary" icon={<UploadOutlined />}>
              上传文件
            </Button>
          </Upload>
        }
      >
        <ProTable<BaaSObjectFileItem>
          rowKey="id"
          search={false}
          options={false}
          dataSource={filesQuery.data?.items ?? []}
          loading={filesQuery.isLoading}
          pagination={{
            current: pagination.current,
            pageSize: pagination.pageSize,
            total: filesQuery.data?.total ?? 0,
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
                    onClick={() => void handleDownload(record)}
                  >
                    下载
                  </Button>
                  <Button
                    type="link"
                    danger
                    icon={<DeleteOutlined />}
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
