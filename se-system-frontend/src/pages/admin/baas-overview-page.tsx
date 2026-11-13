import {
  ProCard,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Col, Empty, Row, Space, Spin, Typography } from "antd";
import { useSyncExternalStore } from "react";
import { Link } from "react-router-dom";

import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { getRequestErrorDescription } from "../../lib/request";
import { getBaaSSummary } from "../../services/baas";

function formatCapacity(bytes: number) {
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

// 合同第11条：BaaS 服务总览页需要清晰展示数据库、对象存储和定时任务能力入口。
export function BaaSOverviewPage() {
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const summaryQuery = useQuery({
    queryKey: ["baas-summary"],
    queryFn: () => getBaaSSummary(),
    enabled: connectivity.browserOnline && connectivity.backendReachable,
  });

  const summaryUnavailable =
    !connectivity.browserOnline ||
    !connectivity.backendReachable ||
    summaryQuery.isError;
  const summary = summaryUnavailable ? undefined : summaryQuery.data;
  const summaryReady = Boolean(summary);

  const renderCapabilityContent = (content: React.ReactNode) => {
    if (!summaryReady) {
      if (!summaryUnavailable && summaryQuery.isLoading) {
        return <Spin />;
      }
      return <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="平台服务暂不可达，正在等待自动恢复" />;
    }
    return content;
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "数据库集合数",
            value: summary?.database.collection_count ?? "-",
            suffix: "个",
          }}
        />
        <StatisticCard
          statistic={{
            title: "对象存储文件数",
            value: summary?.storage.file_count ?? "-",
            suffix: "个",
          }}
        />
        <StatisticCard
          statistic={{
            title: "启用任务数",
            value: summary?.scheduler.active_count ?? "-",
            suffix: "个",
          }}
        />
        <StatisticCard
          statistic={{
            title: "能力容量",
            value: summary ? `${summary.database.database_capacity_gb}GB / ${summary.storage.object_storage_capacity_gb}GB` : "-",
            description: "数据库 ≥10GB，对象存储 ≥50GB",
          }}
        />
      </div>

      {summaryQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="BaaS 服务总览加载失败"
          description={getRequestErrorDescription(summaryQuery.error, "当前无法获取 BaaS 服务运行数据，请稍后重试。")}
          action={<Button onClick={() => void summaryQuery.refetch()}>重试</Button>}
        />
      ) : null}

      {summary?.storage.storage_available === false ? (
        <Alert
          showIcon
          type="warning"
          message="对象存储服务当前不可用"
          description={summary.storage.storage_status_message}
        />
      ) : null}

      <Row gutter={[16, 16]}>
        <Col span={8}>
          <ProCard title="云端数据库服务">
            {renderCapabilityContent(
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Paragraph style={{ marginBottom: 0 }}>
                  提供结构化数据存储、集合管理和记录 CRUD 操作，当前已用容量{" "}
                  {formatCapacity(summary?.database.used_storage_bytes ?? 0)}。
                </Typography.Paragraph>
                <Link to="/admin/baas/database">进入云端数据库管理</Link>
              </Space>,
            )}
          </ProCard>
        </Col>

        <Col span={8}>
          <ProCard title="对象存储服务">
            {renderCapabilityContent(
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Paragraph style={{ marginBottom: 0 }}>
                  支持图片、音视频、文档上传下载与删除，当前已用容量{" "}
                  {formatCapacity(summary?.storage.used_storage_bytes ?? 0)}。
                </Typography.Paragraph>
                <Link to="/admin/baas/storage">进入对象存储管理</Link>
              </Space>,
            )}
          </ProCard>
        </Col>

        <Col span={8}>
          <ProCard title="定时任务服务">
            {renderCapabilityContent(
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Paragraph style={{ marginBottom: 0 }}>
                  支持设备定时控制、数据定时采集和场景定时触发，当前最小精度为{" "}
                  {summary?.scheduler.minute_floor ?? 1} 分钟。
                </Typography.Paragraph>
                <Link to="/admin/baas/scheduler">进入定时任务管理</Link>
              </Space>,
            )}
          </ProCard>
        </Col>

        <Col span={8}>
          <ProCard title="云函数服务">
            {renderCapabilityContent(
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Paragraph style={{ marginBottom: 0 }}>
                  支持 Node.js 与 Python 两种运行时，当前共维护{" "}
                  {summary?.functions.total_count ?? 0} 个云函数，执行时间上限为{" "}
                  {summary?.functions.max_timeout_seconds ?? 60} 秒。
                </Typography.Paragraph>
                <Link to="/admin/baas/functions">进入云函数管理</Link>
              </Space>,
            )}
          </ProCard>
        </Col>

        <Col span={8}>
          <ProCard title="本地部署能力">
            {renderCapabilityContent(
              <Space direction="vertical" size={12} style={{ width: "100%" }}>
                <Typography.Paragraph style={{ marginBottom: 0 }}>
                  当前提供本地与云端两套部署方案，共覆盖{" "}
                  {summary?.deploy.local_service_count ?? 0} 项本地服务编排能力。
                </Typography.Paragraph>
                <Link to="/admin/baas/deploy">进入本地部署说明页</Link>
              </Space>,
            )}
          </ProCard>
        </Col>
      </Row>

    </Space>
  );
}
