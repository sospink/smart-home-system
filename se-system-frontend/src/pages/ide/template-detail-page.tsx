import {
  AppstoreAddOutlined,
  ArrowLeftOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Alert, Button, Descriptions, Empty, List, Space, Tag, Typography } from "antd";
import { useSyncExternalStore } from "react";
import { useNavigate, useParams } from "react-router-dom";

import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import {
  getRequestErrorDescription,
  getRequestErrorStatus,
} from "../../lib/request";
import { getTemplateDetail } from "../../services/templates";

// 合同第44条：模板详情页需完整展示功能、预览、架构、API 与使用指南。
export function TemplateDetailPage() {
  const navigate = useNavigate();
  const { templateCode = "" } = useParams();
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const detailQuery = useQuery({
    queryKey: ["template-detail", templateCode],
    queryFn: () => getTemplateDetail(templateCode),
    enabled: platformReachable && Boolean(templateCode),
  });

  const detailUnavailable = !platformReachable || detailQuery.isError;
  const detail = detailUnavailable ? undefined : detailQuery.data;

  if (!templateCode) {
    return <Empty description="缺少模板标识，无法查看详情" />;
  }

  if (!detail) {
    const errorStatus = getRequestErrorStatus(detailQuery.error);
    const isNotFound = errorStatus === 404;

    return (
      <ProCard loading={detailQuery.isLoading}>
        {!platformReachable ? (
          <Empty description="平台服务暂不可达，正在等待自动恢复" />
        ) : detailQuery.isError ? (
          <Alert
            showIcon
            type={isNotFound ? "warning" : "error"}
            message={isNotFound ? "当前模板不存在" : "模板详情加载失败"}
            description={getRequestErrorDescription(
              detailQuery.error,
              isNotFound
                ? "该模板可能已下线，请返回模板列表重新选择。"
                : "当前无法获取模板详情，请检查网络或服务状态后重试。",
            )}
            action={
              <Space>
                <Button onClick={() => navigate("/ide/templates")}>返回模板列表</Button>
                <Button type="primary" onClick={() => void detailQuery.refetch()}>
                  重新加载
                </Button>
              </Space>
            }
          />
        ) : !detailQuery.isLoading ? (
          <Empty description="当前模板详情不存在" />
        ) : null}
      </ProCard>
    );
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Space>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("/ide/templates")}>
          返回模板列表
        </Button>
        <Button
          type="primary"
          icon={<AppstoreAddOutlined />}
          onClick={() => navigate(`/ide/templates/import?template=${detail.code}`)}
        >
          一键导入模板
        </Button>
      </Space>

      <div className="table-summary">
        <StatisticCard statistic={{ title: "模板分类", value: detail.category }} />
        <StatisticCard statistic={{ title: "适配端", value: detail.target_types.join(" / ") }} />
        <StatisticCard statistic={{ title: "推荐模块数", value: detail.recommended_modules, suffix: "个" }} />
        <StatisticCard statistic={{ title: "推荐组件数", value: detail.recommended_widgets, suffix: "个" }} />
      </div>

      <ProCard title={detail.name}>
        <Space direction="vertical" size={12} style={{ width: "100%" }}>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {detail.summary}
          </Typography.Paragraph>
          <Typography.Paragraph style={{ marginBottom: 0 }}>{detail.description}</Typography.Paragraph>
          <Space wrap>
            {detail.tags.map((tag) => (
              <Tag key={tag}>{tag}</Tag>
            ))}
          </Space>
        </Space>
      </ProCard>

      <Descriptions
        column={2}
        items={[
          { key: "code", label: "模板编码", children: detail.code },
          { key: "version", label: "默认版本", children: detail.default_version },
          {
            key: "scenes",
            label: "覆盖场景",
            span: 2,
            children: (
              <Space wrap>
                {detail.scenes.map((item) => (
                  <Tag key={item} color="blue">
                    {item}
                  </Tag>
                ))}
              </Space>
            ),
          },
        ]}
      />

      <div className="template-detail-grid">
        <ProCard title="功能预览">
          <List
            dataSource={detail.preview_highlights}
            renderItem={(item) => <List.Item>{item}</List.Item>}
          />
        </ProCard>
        <ProCard title="预置模块">
          <List
            dataSource={detail.modules}
            renderItem={(item) => (
              <List.Item>
                <Descriptions column={1} size="small" colon={false}>
                  <Descriptions.Item label="模块名称">{item.name}</Descriptions.Item>
                  <Descriptions.Item label="说明">{item.description}</Descriptions.Item>
                </Descriptions>
              </List.Item>
            )}
          />
        </ProCard>
      </div>

      <div className="template-detail-grid">
        <ProCard title="页面架构说明">
          <List
            dataSource={detail.architecture}
            renderItem={(item) => <List.Item>{item}</List.Item>}
          />
        </ProCard>
        <ProCard title="API 参考">
          <List
            dataSource={detail.api_references}
            renderItem={(item) => (
              <List.Item>
                <Descriptions column={1} size="small" colon={false}>
                  <Descriptions.Item label="接口">
                    <Space size={8} wrap>
                      <Tag color="processing">{item.method}</Tag>
                      <Typography.Text code copyable={{ text: item.path }}>
                        {item.path}
                      </Typography.Text>
                      {item.path.includes(":") ? <Tag color="warning">需替换参数</Tag> : null}
                    </Space>
                  </Descriptions.Item>
                  <Descriptions.Item label="名称">{item.name}</Descriptions.Item>
                  <Descriptions.Item label="说明">{item.description}</Descriptions.Item>
                </Descriptions>
              </List.Item>
            )}
          />
        </ProCard>
      </div>

      <div className="template-detail-grid">
        <ProCard title="使用指南">
          <List dataSource={detail.usage_guide} renderItem={(item) => <List.Item>{item}</List.Item>} />
        </ProCard>
        <ProCard title="模板导入说明">
          <List dataSource={detail.import_guide} renderItem={(item) => <List.Item>{item}</List.Item>} />
        </ProCard>
      </div>
    </Space>
  );
}
