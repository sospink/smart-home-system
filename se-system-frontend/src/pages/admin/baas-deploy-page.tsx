import {
  CloudServerOutlined,
  CopyOutlined,
  DownloadOutlined,
  DesktopOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProTable,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { App, Button, Descriptions, Empty, Segmented, Space, Tag, Typography } from "antd";
import { useMemo, useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import {
  exportBaaSDeployProfile,
  getBaaSDeployProfiles,
} from "../../services/baas";
import type { BaaSDeployProfile } from "../../types/api";

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(url);
}

// 合同第16条：本地部署说明页需展示本地化部署方案、环境变量、服务清单和导出能力。
export function BaaSDeployPage() {
  const { message } = App.useApp();
  const [target, setTarget] = useState<"local" | "cloud">("local");

  const deployQuery = useQuery({
    queryKey: ["baas-deploy-profiles"],
    queryFn: () => getBaaSDeployProfiles(),
  });

  const profile = useMemo<BaaSDeployProfile | undefined>(() => {
    if (!deployQuery.data) {
      return undefined;
    }
    return target === "cloud" ? deployQuery.data.cloud : deployQuery.data.local;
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
      const filename = type === "compose" ? `baas-${target}-compose.yaml` : `baas-${target}.env`;
      downloadBlob(response.data, filename);
      message.success(`导出${type === "compose" ? "Compose" : "环境变量"}文件成功`);
    } catch {
      message.error("导出部署文件失败");
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "本地服务数", value: deployQuery.data?.local.services.length ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "云端服务数", value: deployQuery.data?.cloud.services.length ?? 0, suffix: "项" }} />
        <StatisticCard statistic={{ title: "数据库容量", value: `${profile?.database_capacity_gb ?? 10} GB` }} />
        <StatisticCard statistic={{ title: "对象存储容量", value: `${profile?.object_storage_capacity_gb ?? 50} GB` }} />
      </div>

      <ProCard
        title="部署目标切换"
        extra={
          <Segmented
            value={target}
            onChange={(value) => setTarget(value as "local" | "cloud")}
            options={[
              {
                label: "本地化部署",
                value: "local",
                icon: <DesktopOutlined />,
              },
              {
                label: "云端部署",
                value: "cloud",
                icon: <CloudServerOutlined />,
              },
            ]}
          />
        }
      >
        {!profile ? (
          <Empty description="当前未获取到本地部署方案，请稍后刷新重试。" />
        ) : (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions
              bordered
              size="small"
              column={2}
              items={[
                { key: "name", label: "部署方案", children: <HorizontalText value={profile.name} strong /> },
                { key: "target", label: "部署目标", children: <Tag color={target === "local" ? "gold" : "blue"}>{target === "local" ? "本地化部署" : "云端部署"}</Tag> },
                { key: "desc", label: "适用说明", children: <HorizontalText value={profile.description} maxWidth={460} /> },
                { key: "command", label: "启动命令", children: <HorizontalText value={profile.start_command} copyable maxWidth={460} /> },
                { key: "timeout", label: "云函数时限", children: <HorizontalText value={`${profile.max_function_timeout_seconds} 秒`} /> },
                { key: "capacity", label: "容量指标", children: <HorizontalText value={`数据库 ${profile.database_capacity_gb}GB / 对象存储 ${profile.object_storage_capacity_gb}GB`} /> },
              ]}
            />

            <ProCard split="vertical" gutter={16}>
              <ProCard title="部署步骤" colSpan="34%">
                <ol className="baas-step-list">
                  {profile.steps.map((step) => (
                    <li key={step}>{step}</li>
                  ))}
                </ol>
              </ProCard>
              <ProCard title="服务清单" colSpan="66%">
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
                      width: 320,
                      render: (_, record) => <HorizontalText value={record.description} maxWidth={300} />,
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
            </ProCard>

            <ProCard split="vertical" gutter={16}>
              <ProCard title="环境变量清单" colSpan="52%">
                <ProTable
                  rowKey="key"
                  search={false}
                  options={false}
                  pagination={false}
                  scroll={{ x: "max-content" }}
                  dataSource={profile.env_vars}
                  columns={[
                    {
                      title: "变量名",
                      dataIndex: "key",
                      width: 200,
                      render: (_, record) => <HorizontalText value={record.key} copyable strong maxWidth={180} />,
                    },
                    {
                      title: "示例值",
                      dataIndex: "example",
                      width: 180,
                      render: (_, record) => <HorizontalText value={record.example} copyable maxWidth={160} />,
                    },
                    {
                      title: "说明",
                      dataIndex: "description",
                      width: 280,
                      render: (_, record) => <HorizontalText value={record.description} maxWidth={260} />,
                    },
                    {
                      title: "必填",
                      dataIndex: "required",
                      width: 90,
                      render: (_, record) => <Tag color={record.required ? "error" : "default"}>{record.required ? "必填" : "可选"}</Tag>,
                    },
                  ]}
                />
              </ProCard>
              <ProCard
                title="导出与复制"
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
                      <Button icon={<CopyOutlined />} onClick={() => void handleCopy(profile.compose_yaml, "复制 Compose 成功")}>
                        复制
                      </Button>
                    </div>
                    <pre className="baas-code-block baas-code-block--dark">{profile.compose_yaml}</pre>
                  </div>

                  <div>
                    <div className="baas-code-toolbar">
                      <Typography.Text strong>环境变量示例</Typography.Text>
                      <Button icon={<CopyOutlined />} onClick={() => void handleCopy(profile.env_example, "复制环境变量成功")}>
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
