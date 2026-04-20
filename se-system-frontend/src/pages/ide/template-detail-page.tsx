import {
  AppstoreAddOutlined,
  ArrowLeftOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProDescriptions,
  StatisticCard,
} from "@ant-design/pro-components";
import { useQuery } from "@tanstack/react-query";
import { Button, Descriptions, Empty, List, Space, Tag, Typography } from "antd";
import { useNavigate, useParams } from "react-router-dom";

import { getTemplateDetail } from "../../services/templates";

// 合同第44条：模板详情页需完整展示功能、预览、架构、API 与使用指南。
export function TemplateDetailPage() {
  const navigate = useNavigate();
  const { templateCode = "" } = useParams();

  const detailQuery = useQuery({
    queryKey: ["template-detail", templateCode],
    queryFn: () => getTemplateDetail(templateCode),
    enabled: Boolean(templateCode),
  });

  const detail = detailQuery.data;

  if (!templateCode) {
    return <Empty description="缺少模板标识，无法查看详情" />;
  }

  if (!detail) {
    return (
      <ProCard loading={detailQuery.isLoading}>
        {!detailQuery.isLoading ? <Empty description="当前模板详情不存在" /> : null}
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

      <ProDescriptions
        column={2}
        dataSource={detail}
        columns={[
          { title: "模板编码", dataIndex: "code" },
          { title: "默认版本", dataIndex: "default_version" },
          {
            title: "覆盖场景",
            dataIndex: "scenes",
            span: 2,
            render: (_, record) => (
              <Space wrap>
                {record.scenes.map((item) => (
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
                  <Descriptions.Item label="接口">{`${item.method} ${item.path}`}</Descriptions.Item>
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
