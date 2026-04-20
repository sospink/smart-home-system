import {
  CopyOutlined,
  LinkOutlined,
  ShareAltOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProFormSelect,
  ProFormText,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Descriptions, Empty, QRCode, Space, Tag, Typography, message } from "antd";
import { useMemo, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import { getRequestErrorDescription } from "../../lib/request";
import { listProjects } from "../../services/projects";
import { listReleases } from "../../services/releases";
import type { AppReleaseItem } from "../../types/api";

interface DomainFilters {
  projectId?: number;
  publishTarget: string;
  keyword: string;
}

interface DomainPagination {
  current: number;
  pageSize: number;
}

const initialFilters: DomainFilters = {
  projectId: undefined,
  publishTarget: "",
  keyword: "",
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

function renderPublishTarget(target: AppReleaseItem["publish_target"]) {
  if (target === "local") {
    return <Tag color="gold">本地部署</Tag>;
  }

  return <Tag color="blue">云端部署</Tag>;
}

// 合同第33条：发布应用后必须展示自动分配的访问域名和独立访问地址。
export function AppDomainPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [filters, setFilters] = useState<DomainFilters>({
    ...initialFilters,
    projectId: searchParams.get("projectId")
      ? Number(searchParams.get("projectId"))
      : undefined,
  });
  const [pagination, setPagination] = useState<DomainPagination>({
    current: 1,
    pageSize: 8,
  });
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>();

  const projectsQuery = useQuery({
    queryKey: ["project-options"],
    queryFn: () =>
      listProjects({
        page: 1,
        pageSize: 50,
      }),
  });

  const releasesQuery = useQuery({
    queryKey: ["domain-releases", filters, pagination],
    queryFn: () =>
      listReleases({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        publishTarget: filters.publishTarget,
        keyword: filters.keyword,
      }),
  });

  const releaseItems = releasesQuery.data?.items ?? [];
  const selectedRelease =
    releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0];
  const cloudCount = releaseItems.filter((item) => item.publish_target === "cloud").length;
  const localCount = releaseItems.filter((item) => item.publish_target === "local").length;
  const projectCount = new Set(releaseItems.map((item) => item.project_id)).size;

  const projectOptions = useMemo(
    () =>
      (projectsQuery.data?.items ?? []).map((project) => ({
        label: `${project.name}（${project.project_code}）`,
        value: project.id,
      })),
    [projectsQuery.data],
  );

  const handleCopy = async (value: string, successText: string) => {
    try {
      await navigator.clipboard.writeText(value);
      message.success(successText);
    } catch {
      message.error("复制失败，请重试");
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{ title: "域名记录数", value: releasesQuery.data?.total ?? 0, suffix: "条" }}
        />
        <StatisticCard statistic={{ title: "云端域名", value: cloudCount, suffix: "条" }} />
        <StatisticCard statistic={{ title: "本地域名", value: localCount, suffix: "条" }} />
        <StatisticCard statistic={{ title: "覆盖项目", value: projectCount, suffix: "个" }} />
      </div>

      {projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目选项加载失败"
          description={getRequestErrorDescription(
            projectsQuery.error,
            "当前无法获取应用项目列表，请稍后刷新重试。",
          )}
        />
      ) : null}

      {releasesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="域名分配记录加载失败"
          description={getRequestErrorDescription(
            releasesQuery.error,
            "当前无法获取域名分配记录，请稍后刷新重试。",
          )}
        />
      ) : null}

      <ProCard
        title="域名分配结果区"
        extra={
          selectedRelease ? (
            <Space size={8}>
              <Button
                icon={<CopyOutlined />}
                onClick={() => void handleCopy(selectedRelease.domain, "复制独立域名成功")}
              >
                复制域名
              </Button>
              <Button
                type="primary"
                icon={<LinkOutlined />}
                onClick={() =>
                  window.open(selectedRelease.access_url, "_blank", "noopener,noreferrer")
                }
              >
                打开访问地址
              </Button>
            </Space>
          ) : null
        }
      >
        {!selectedRelease ? (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="当前还没有可用的域名分配记录，请先完成一次应用发布。"
          />
        ) : (
          <div className="package-preview">
            <div className="package-preview__meta">
              <Descriptions
                column={2}
                size="small"
                bordered
                items={[
                  {
                    key: "projectName",
                    label: "所属项目",
                    children: <HorizontalText value={selectedRelease.project_name} />,
                  },
                  {
                    key: "releaseName",
                    label: "发布名称",
                    children: <HorizontalText value={selectedRelease.release_name} />,
                  },
                  {
                    key: "publishTarget",
                    label: "发布目标",
                    children: renderPublishTarget(selectedRelease.publish_target),
                  },
                  {
                    key: "domainStatus",
                    label: "分配状态",
                    children: <Tag color="success">已自动分配</Tag>,
                  },
                  {
                    key: "domain",
                    label: "独立域名",
                    span: 2,
                    children: <HorizontalText value={selectedRelease.domain} copyable />,
                  },
                  {
                    key: "accessUrl",
                    label: "访问地址",
                    span: 2,
                    children: <HorizontalText value={selectedRelease.access_url} copyable />,
                  },
                  {
                    key: "summary",
                    label: "分配说明",
                    span: 2,
                    children: (
                      <HorizontalText
                        value={selectedRelease.summary || "当前发布记录已自动生成独立域名。"}
                        maxWidth={560}
                      />
                    ),
                  },
                  {
                    key: "createdAt",
                    label: "分配时间",
                    children: <HorizontalText value={formatDateTime(selectedRelease.created_at)} />,
                  },
                  {
                    key: "publishedBy",
                    label: "发布人",
                    children: <HorizontalText value={selectedRelease.published_by} />,
                  },
                ]}
              />
            </div>
            <div className="package-preview__qrcode">
              <QRCode value={selectedRelease.access_url} size={176} />
              <Typography.Text type="secondary">
                扫码可直接打开当前独立访问地址，便于现场验证域名访问效果。
              </Typography.Text>
            </div>
          </div>
        )}
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          initialValues={filters}
          submitter={{
            searchConfig: {
              submitText: "域名筛选",
              resetText: "重置条件",
            },
          }}
          onFinish={async (values) => {
            setFilters({
              projectId: values.projectId ? Number(values.projectId) : undefined,
              publishTarget: values.publishTarget ?? "",
              keyword: values.keyword ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
          }}
        >
          <ProFormSelect
            name="projectId"
            label="所属项目"
            width="md"
            options={projectOptions}
            placeholder="全部项目"
          />
          <ProFormSelect
            name="publishTarget"
            label="发布目标"
            options={[
              { label: "云端部署", value: "cloud" },
              { label: "本地部署", value: "local" },
            ]}
            placeholder="全部目标"
          />
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="发布编号 / 项目名称 / 独立域名"
          />
        </QueryFilter>
      </ProCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={releasesQuery.isLoading}
        dataSource={releaseItems}
        headerTitle="域名分配记录"
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        onRow={(record) => ({
          onClick: () => setSelectedReleaseId(record.id),
        })}
        locale={{
          emptyText: releasesQuery.isLoading
            ? "域名分配记录加载中"
            : "当前筛选条件下暂无可用的域名分配记录。",
        }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releasesQuery.data?.total ?? 0,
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
            title: "发布编号",
            dataIndex: "release_code",
            width: 260,
            render: (_, record) => (
              <div className="table-inline-cell">
                <HorizontalText value={record.release_code} strong maxWidth={180} />
                {record.id === selectedRelease?.id ? <Tag color="blue">当前预览</Tag> : null}
              </div>
            ),
          },
          {
            title: "所属项目",
            dataIndex: "project_name",
            width: 160,
            render: (_, record) => (
              <HorizontalText value={record.project_name} maxWidth={128} />
            ),
          },
          {
            title: "发布目标",
            dataIndex: "publish_target",
            width: 120,
            render: (_, record) => renderPublishTarget(record.publish_target),
          },
          {
            title: "独立域名",
            dataIndex: "domain",
            width: 260,
            render: (_, record) => (
              <HorizontalText value={record.domain} maxWidth={220} copyable />
            ),
          },
          {
            title: "访问地址",
            dataIndex: "access_url",
            width: 280,
            render: (_, record) => (
              <HorizontalText value={record.access_url} maxWidth={240} copyable />
            ),
          },
          {
            title: "分配时间",
            dataIndex: "created_at",
            width: 180,
            render: (_, record) => (
              <HorizontalText value={formatDateTime(record.created_at)} maxWidth={136} />
            ),
          },
          {
            title: "操作",
            key: "actions",
            width: 260,
            fixed: "right",
            render: (_, record) => (
              <div className="table-inline-actions">
                <Button
                  size="small"
                  type="link"
                  onClick={() => void handleCopy(record.domain, "复制独立域名成功")}
                >
                  复制域名
                </Button>
                <Button
                  size="small"
                  type="link"
                  onClick={() => setSelectedReleaseId(record.id)}
                >
                  查看详情
                </Button>
                <Button
                  size="small"
                  type="link"
                  icon={<ShareAltOutlined />}
                  onClick={() => navigate(`/admin/apps/share?projectId=${record.project_id}`)}
                >
                  去分享页
                </Button>
              </div>
            ),
          },
        ]}
      />
    </Space>
  );
}
