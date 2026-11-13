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
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Descriptions, Empty, QRCode, Space, Tag, Typography } from "antd";
import { useMemo, useState, useSyncExternalStore } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import { StandardFilterCard } from "../../components/common/standard-filter-card";
import { copyTextToClipboard } from "../../lib/clipboard";
import { chooseExternalNavigation } from "../../lib/external-navigation";
import { getPlatformConnectivitySnapshot, isPlatformQueryDataFresh, subscribePlatformConnectivity } from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getProjectOptionsQueryKey, listProjects, projectOptionsStaleTime } from "../../services/projects";
import { listReleases } from "../../services/releases";
import { useAuthStore } from "../../stores/auth-store";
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
  const { message, modal } = App.useApp();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const tenantCode = useAuthStore((state) => state.user?.tenant_code);
  const requestedProjectId = Number(searchParams.get("projectId"));
  const [initialProjectId] = useState(() => Number.isSafeInteger(requestedProjectId) && requestedProjectId > 0
    ? requestedProjectId
    : undefined);
  const filterInitialValues = useMemo(
    () => ({ ...initialFilters, projectId: initialProjectId }),
    [initialProjectId],
  );

  const handleOpenURL = (url: string) => {
    chooseExternalNavigation(modal, url, "访问地址");
  };
  const [filters, setFilters] = useState<DomainFilters>(filterInitialValues);
  const [pagination, setPagination] = useState<DomainPagination>({
    current: 1,
    pageSize: 8,
  });
  const [selectedReleaseId, setSelectedReleaseId] = useState<number>();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const projectsQuery = useQuery({
    queryKey: getProjectOptionsQueryKey(tenantCode),
    queryFn: () =>
      listProjects({
        page: 1,
        pageSize: 100,
      }),
    enabled: platformReachable,
    staleTime: projectOptionsStaleTime,
  });

  const releasesQuery = useQuery({
    queryKey: ["domain-releases", filters, pagination],
    queryFn: () =>
      listReleases({
        page: pagination.current,
        pageSize: pagination.pageSize,
        projectId: filters.projectId,
        status: "success",
        publishTarget: filters.publishTarget,
        keyword: filters.keyword,
      }),
    enabled: platformReachable,
  });

  const releaseQueryFresh = isPlatformQueryDataFresh(releasesQuery.dataUpdatedAt, connectivity.lastRecoveredAt);
  const projectQueryFresh = isPlatformQueryDataFresh(projectsQuery.dataUpdatedAt, connectivity.lastRecoveredAt);
  const releaseDataUnavailable = releasesQuery.isError || !platformReachable || !releaseQueryFresh;
  const projectOptionsUnavailable = projectsQuery.isError || !platformReachable || !projectQueryFresh;
  const releaseItems = releaseDataUnavailable ? [] : releasesQuery.data?.items ?? [];
  const selectedRelease =
    releaseItems.find((item) => item.id === selectedReleaseId) ?? releaseItems[0];
  const cloudCount = releaseItems.filter((item) => item.publish_target === "cloud").length;
  const localCount = releaseItems.filter((item) => item.publish_target === "local").length;
  const projectCount = new Set(releaseItems.map((item) => item.project_id)).size;
  const releaseStatsUnavailable = releaseDataUnavailable || !releasesQuery.data;

  const projectOptions = useMemo(
    () =>
      (projectOptionsUnavailable ? [] : projectsQuery.data?.items ?? []).map((project) => ({
        label: `${project.name}（${project.project_code}）`,
        value: project.id,
      })),
    [projectOptionsUnavailable, projectsQuery.data],
  );

  const handleCopy = async (value: string, successText: string) => {
    if (!value?.trim()) {
      message.warning("当前没有可复制的域名");
      return;
    }

    try {
      const copied = await copyTextToClipboard(value);
      if (!copied) {
        message.error("复制失败，请检查浏览器剪贴板权限后重试");
        return;
      }

      message.success(successText);
    } catch {
      message.error("复制失败，请检查浏览器剪贴板权限后重试");
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{ title: "域名记录数", value: releasesQuery.data?.total ?? 0, suffix: releaseStatsUnavailable ? undefined : "条", formatter: releaseStatsUnavailable ? () => "-" : undefined }}
        />
        <StatisticCard statistic={{ title: "当前页云端域名", value: cloudCount, suffix: releaseStatsUnavailable ? undefined : "条", formatter: releaseStatsUnavailable ? () => "-" : undefined }} />
        <StatisticCard statistic={{ title: "当前页本地域名", value: localCount, suffix: releaseStatsUnavailable ? undefined : "条", formatter: releaseStatsUnavailable ? () => "-" : undefined }} />
        <StatisticCard statistic={{ title: "当前页覆盖项目", value: projectCount, suffix: releaseStatsUnavailable ? undefined : "个", formatter: releaseStatsUnavailable ? () => "-" : undefined }} />
      </div>

      {platformReachable && projectsQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用项目选项加载失败"
          description={getRequestErrorDescription(
            projectsQuery.error,
            "当前无法获取应用项目列表，请稍后刷新重试。",
          )}
          action={<Button onClick={() => void projectsQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {platformReachable && releasesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="域名分配记录加载失败"
          description={getRequestErrorDescription(
            releasesQuery.error,
            "当前无法获取域名分配记录，请稍后刷新重试。",
          )}
          action={<Button onClick={() => void releasesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      <ProCard
        title="域名分配结果区"
        extra={
          selectedRelease ? (
            <Space size={8}>
              <Button
                icon={<CopyOutlined />}
                disabled={releaseDataUnavailable}
                onClick={() => void handleCopy(selectedRelease.domain, "复制独立域名成功")}
              >
                复制域名
              </Button>
              <Button
                type="primary"
                icon={<LinkOutlined />}
                disabled={releaseDataUnavailable}
                onClick={() => handleOpenURL(selectedRelease.access_url)}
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
            description={releaseDataUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "当前还没有可用的域名分配记录，请先完成一次应用发布。"}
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

      <StandardFilterCard
        title="域名筛选"
        initialValues={filterInitialValues}
        onFinish={async (values) => {
            const projectId = values.projectId ? Number(values.projectId) : undefined;
            setFilters({
              projectId,
              publishTarget: values.publishTarget ?? "",
              keyword: values.keyword ?? "",
            });
            const nextSearchParams = new URLSearchParams(searchParams);
            if (projectId) {
              nextSearchParams.set("projectId", String(projectId));
            } else {
              nextSearchParams.delete("projectId");
            }
            setSearchParams(nextSearchParams, { replace: true });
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
      </StandardFilterCard>

      <ProTable<AppReleaseItem>
        rowKey="id"
        search={false}
        options={false}
        loading={platformReachable && (releasesQuery.isLoading || releasesQuery.isFetching)}
        dataSource={releaseItems}
        headerTitle="域名分配记录"
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        onRow={(record) => ({
          onClick: () => setSelectedReleaseId(record.id),
        })}
        locale={{
          emptyText: releaseDataUnavailable
            ? "平台服务暂不可达，正在等待自动恢复"
            : "当前筛选条件下暂无可用的域名分配记录。",
        }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: releaseDataUnavailable ? 0 : releasesQuery.data?.total ?? 0,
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
                  type="primary"
                  disabled={releaseDataUnavailable}
                  onClick={() => void handleCopy(record.domain, "复制独立域名成功")}
                >
                  复制域名
                </Button>
                <Button
                  size="small"
                  disabled={releaseDataUnavailable}
                  onClick={() => setSelectedReleaseId(record.id)}
                >
                  查看详情
                </Button>
                <Button
                  size="small"
                  icon={<ShareAltOutlined />}
                  disabled={releaseDataUnavailable}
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
