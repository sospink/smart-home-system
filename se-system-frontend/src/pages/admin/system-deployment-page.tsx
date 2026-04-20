import {
  CloudServerOutlined,
  CopyOutlined,
  DesktopOutlined,
  DownloadOutlined,
  LinkOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProDescriptions,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { App, Button, Empty, Segmented, Space, Tag, Timeline, Typography } from "antd";
import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";

import { HorizontalText } from "../../components/common/horizontal-text";
import { exportBaaSDeployProfile, getBaaSDeployProfiles } from "../../services/baas";
import type { BaaSDeployProfile } from "../../types/api";

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(url);
}

// 合同第2条：部署模式配置页需展示本地化部署与云端部署两种模式，并支持查看配置说明与交付内容。
export function SystemDeploymentPage() {
  const { message } = App.useApp();
  const navigate = useNavigate();
  const [target, setTarget] = useState<"local" | "cloud">("cloud");

  const deployQuery = useQuery({
    queryKey: ["system-deploy-profiles"],
    queryFn: () => getBaaSDeployProfiles(),
  });

  const profile = useMemo<BaaSDeployProfile | undefined>(() => {
    if (!deployQuery.data) {
      return undefined;
    }

    return target === "local" ? deployQuery.data.local : deployQuery.data.cloud;
  }, [deployQuery.data, target]);

  const handleCopy = async (value: string, successText: string) => {
    try {
      await navigator.clipboard.writeText(value);
      message.success(successText);
    } catch {
      message.error("复制失败，请稍后重试");
    }
  };

  const handleExport = async (type: "compose" | "env") => {
    if (!profile) {
      return;
    }

    try {
      const response = await exportBaaSDeployProfile(target, type);
      const filename = type === "compose" ? `platform-${target}-compose.yaml` : `platform-${target}.env`;
      downloadBlob(response.data, filename);
      message.success(`导出${type === "compose" ? "Compose" : "环境变量"}成功`);
    } catch {
      message.error("导出部署配置失败");
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "部署模式", value: 2, suffix: "种" }} />
        <StatisticCard
          statistic={{
            title: "当前查看",
            value: target === "local" ? "本地化部署" : "云端部署",
          }}
        />
        <StatisticCard
          statistic={{
            title: "数据库容量",
            value: `${profile?.database_capacity_gb ?? 10} GB`,
          }}
        />
        <StatisticCard
          statistic={{
            title: "对象存储容量",
            value: `${profile?.object_storage_capacity_gb ?? 50} GB`,
          }}
        />
      </div>

      <ProCard
        title="部署模式配置"
        extra={
          <Segmented
            value={target}
            onChange={(value) => setTarget(value as "local" | "cloud")}
            options={[
              { label: "本地化部署", value: "local", icon: <DesktopOutlined /> },
              { label: "云端部署", value: "cloud", icon: <CloudServerOutlined /> },
            ]}
          />
        }
      >
        {!profile ? (
          <Empty description="暂未获取到部署模式配置，请稍后刷新重试。" />
        ) : (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <ProDescriptions
              column={2}
              dataSource={profile}
              columns={[
                {
                  title: "方案名称",
                  dataIndex: "name",
                  render: (_, record) => <HorizontalText value={record.name} strong maxWidth={260} />,
                },
                {
                  title: "当前模式",
                  dataIndex: "target",
                  render: (_, record) => (
                    <Tag color={record.target === "local" ? "gold" : "blue"}>
                      {record.target === "local" ? "本地化部署" : "云端部署"}
                    </Tag>
                  ),
                },
                {
                  title: "适用说明",
                  dataIndex: "description",
                  span: 2,
                  render: (_, record) => <HorizontalText value={record.description} maxWidth={820} />,
                },
                {
                  title: "启动命令",
                  dataIndex: "start_command",
                  render: (_, record) => <HorizontalText value={record.start_command} copyable maxWidth={340} />,
                },
                {
                  title: "云函数时限",
                  dataIndex: "max_function_timeout_seconds",
                  render: (_, record) => <HorizontalText value={`${record.max_function_timeout_seconds} 秒`} />,
                },
              ]}
            />

            <ProCard split="vertical" gutter={16}>
              <ProCard colSpan="58%" title="部署步骤与能力边界">
                <Timeline
                  items={profile.steps.map((step) => ({
                    color: "blue",
                    children: step,
                  }))}
                />
              </ProCard>
              <ProCard
                colSpan="42%"
                title="平台交付说明"
                extra={
                  <Button type="link" onClick={() => navigate("/admin/baas/deploy")}>
                    查看 BaaS 部署详情
                  </Button>
                }
              >
                <Space direction="vertical" size={12} style={{ width: "100%" }}>
                  <Tag color="green" bordered={false}>
                    已支持 MySQL / Redis / MinIO 组合部署
                  </Tag>
                  <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
                    当前平台默认推荐“核心服务先落地，重型中间件分阶段后置”的交付策略，
                    先完成管理控制台、工作台、模板库、BaaS 与数据服务闭环，再进入数字大屏与真实设备接入阶段。
                  </Typography.Paragraph>
                  <Button
                    icon={<LinkOutlined />}
                    onClick={() => navigate("/ide/projects/new")}
                  >
                    继续新建 Web / H5 项目
                  </Button>
                </Space>
              </ProCard>
            </ProCard>

            <ProCard split="vertical" gutter={16}>
              <ProCard title="服务清单" colSpan="52%">
                <ProTable
                  rowKey="code"
                  search={false}
                  options={false}
                  pagination={false}
                  scroll={{ x: "max-content" }}
                  dataSource={profile.services}
                  columns={[
                    {
                      title: "服务名称",
                      dataIndex: "name",
                      width: 160,
                      render: (_, record) => <HorizontalText value={record.name} strong maxWidth={140} />,
                    },
                    {
                      title: "用途说明",
                      dataIndex: "description",
                      width: 300,
                      render: (_, record) => <HorizontalText value={record.description} maxWidth={280} />,
                    },
                    {
                      title: "默认端口",
                      dataIndex: "default_port",
                      width: 120,
                      render: (_, record) => <HorizontalText value={record.default_port} />,
                    },
                  ]}
                />
              </ProCard>
              <ProCard
                title="导出交付内容"
                colSpan="48%"
                extra={
                  <Space>
                    <Button icon={<DownloadOutlined />} onClick={() => void handleExport("compose")}>
                      导出 Compose
                    </Button>
                    <Button icon={<DownloadOutlined />} onClick={() => void handleExport("env")}>
                      导出 .env
                    </Button>
                  </Space>
                }
              >
                <Space direction="vertical" size={16} style={{ width: "100%" }}>
                  <div>
                    <div className="baas-code-toolbar">
                      <Typography.Text strong>docker-compose 配置</Typography.Text>
                      <Button
                        icon={<CopyOutlined />}
                        onClick={() => void handleCopy(profile.compose_yaml, "复制 Compose 配置成功")}
                      >
                        复制
                      </Button>
                    </div>
                    <pre className="baas-code-block baas-code-block--dark">{profile.compose_yaml}</pre>
                  </div>
                  <div>
                    <div className="baas-code-toolbar">
                      <Typography.Text strong>环境变量示例</Typography.Text>
                      <Button
                        icon={<CopyOutlined />}
                        onClick={() => void handleCopy(profile.env_example, "复制环境变量成功")}
                      >
                        复制
                      </Button>
                    </div>
                    <pre className="baas-code-block">{profile.env_example}</pre>
                  </div>
                </Space>
              </ProCard>
            </ProCard>
          </Space>
        )}
      </ProCard>
    </Space>
  );
}
