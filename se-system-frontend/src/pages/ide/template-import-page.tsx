import {
  ArrowLeftOutlined,
  CheckCircleOutlined,
} from "@ant-design/icons";
import {
  ProCard,
  ProForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Alert, App, Button, Descriptions, Empty, Form, List, Space, Tag } from "antd";
import { useEffect, useMemo, useSyncExternalStore } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import {
  getRequestErrorDescription,
  getRequestErrorMessage,
} from "../../lib/request";
import { importTemplate, listTemplates } from "../../services/templates";
import { useAuthStore } from "../../stores/auth-store";
import type { TemplateImportPayload } from "../../types/api";

// 合同第45条：模板一键导入页需支持选择模板、创建项目并返回导入结果。
export function TemplateImportPage() {
  const { message } = App.useApp();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const currentUser = useAuthStore((state) => state.user);
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;
  const [form] = Form.useForm();
  const selectedTemplateCode = searchParams.get("template") ?? "";

  const templateQuery = useQuery({
    queryKey: ["template-import-options"],
    queryFn: () => listTemplates({}),
    enabled: platformReachable,
  });

  const templatesUnavailable = !platformReachable || templateQuery.isError;
  const templateData = templatesUnavailable ? undefined : templateQuery.data;

  const selectedTemplate = useMemo(
    () => templateData?.items.find((item) => item.code === selectedTemplateCode) ?? templateData?.items[0],
    [selectedTemplateCode, templateData],
  );
  const importUnavailable = templatesUnavailable || !templateData || templateQuery.isFetching;

  const importMutation = useMutation({
    mutationFn: ({
      templateCode,
      payload,
    }: {
      templateCode: string;
      payload: TemplateImportPayload;
    }) => importTemplate(templateCode, payload),
    onSuccess: () => message.success("模板导入成功"),
    onError: (error) =>
      message.error(getRequestErrorMessage(error, "模板导入失败，请检查导入参数")),
  });

  useEffect(() => {
    if (!selectedTemplate) {
      return;
    }

    form.setFieldsValue({
      template_code: selectedTemplate.code,
      target_type: selectedTemplate.target_types[0] ?? "Web",
      owner_name: currentUser?.display_name ?? "系统管理员",
    });
  }, [currentUser?.display_name, form, selectedTemplate]);

  const resetImportForm = () => {
    importMutation.reset();
    form.setFieldsValue({
      template_code: selectedTemplate?.code,
      target_type: selectedTemplate?.target_types[0] ?? "Web",
      project_name: undefined,
      project_code: undefined,
      owner_name: currentUser?.display_name ?? "系统管理员",
      description: undefined,
    });
  };

  if (!templatesUnavailable && !templateQuery.isLoading && !selectedTemplate) {
    return <Empty description="当前没有可导入的模板" />;
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      {templateQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="模板列表加载失败"
          description={getRequestErrorDescription(
            templateQuery.error,
            "当前无法获取应用模板列表，请稍后刷新重试。",
          )}
        />
      ) : null}

      <Space>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("/ide/templates")}>
          返回模板列表
        </Button>
      </Space>

      <div className="table-summary">
        <StatisticCard statistic={{ title: "当前模板", value: selectedTemplate?.name ?? "-" }} />
        <StatisticCard statistic={{ title: "模板分类", value: selectedTemplate?.category ?? "-" }} />
        <StatisticCard statistic={{ title: "适配端", value: selectedTemplate?.target_types.join(" / ") ?? "-" }} />
        <StatisticCard statistic={{ title: "导入动作", value: templatesUnavailable ? "-" : "创建真实项目" }} />
      </div>

      <ProCard title="模板导入说明">
        当前页面会根据选择的模板自动创建真实应用项目，并可继续进入工作台、项目管理或发布链路。
      </ProCard>

      <div className="template-detail-grid">
        <ProCard title="导入配置">
          <ProForm
            form={form}
            submitter={{
              render: () => (
                <Space>
                  <Button onClick={resetImportForm}>重置</Button>
                  <Button type="primary" htmlType="submit" loading={importMutation.isPending} disabled={importUnavailable}>
                    一键导入模板
                  </Button>
                </Space>
              ),
            }}
            onFinish={async (values) => {
              if (importUnavailable) {
                message.warning("平台服务暂不可达，当前无法导入模板");
                return false;
              }
              const templateCode = values.template_code as string;
              setSearchParams({ template: templateCode });
              await importMutation.mutateAsync({
                templateCode,
                payload: {
                  project_name: values.project_name,
                  project_code: values.project_code,
                  target_type: values.target_type,
                  owner_name: values.owner_name,
                  description: values.description,
                },
              });
              return true;
            }}
          >
            <ProFormSelect
              name="template_code"
              label="模板"
              options={(templateData?.items ?? []).map((item) => ({
                label: item.name,
                value: item.code,
              }))}
              fieldProps={{
                disabled: importUnavailable,
                onChange: (value) => {
                  const nextTemplate = templateData?.items.find((item) => item.code === value);
                  setSearchParams({ template: String(value) });
                  form.setFieldsValue({ target_type: nextTemplate?.target_types[0] ?? "Web" });
                },
              }}
              rules={[{ required: true }]}
            />
            <ProFormText name="project_name" label="项目名称" placeholder="例如：照明中控演示项目" rules={[{ required: true }]} />
            <ProFormText name="project_code" label="项目编码" placeholder="可留空自动生成" />
            <ProFormSelect
              name="target_type"
              label="目标类型"
              options={(selectedTemplate?.target_types ?? ["Web"]).map((item) => ({
                label: item,
                value: item,
              }))}
              rules={[{ required: true }]}
            />
            <ProFormText name="owner_name" label="项目负责人" />
            <ProFormTextArea name="description" label="项目说明" fieldProps={{ rows: 4 }} />
          </ProForm>
        </ProCard>

        <ProCard title="模板摘要" loading={templateQuery.isLoading && !templatesUnavailable}>
          {selectedTemplate ? (
            <Descriptions column={1} size="small">
              <Descriptions.Item label="模板名称">{selectedTemplate.name}</Descriptions.Item>
              <Descriptions.Item label="模板摘要">{selectedTemplate.summary}</Descriptions.Item>
              <Descriptions.Item label="模板标签">
                <Space wrap>
                  {selectedTemplate.tags.map((tag) => (
                    <Tag key={tag}>{tag}</Tag>
                  ))}
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="覆盖场景">
                <Space wrap>
                  {selectedTemplate.scenes.map((item) => (
                    <Tag color="blue" key={item}>
                      {item}
                    </Tag>
                  ))}
                </Space>
              </Descriptions.Item>
            </Descriptions>
          ) : (
            <Empty description={templatesUnavailable ? "平台服务暂不可达，正在等待自动恢复" : "请选择模板后查看摘要"} />
          )}
        </ProCard>
      </div>

      {importMutation.data && platformReachable ? (
        <ProCard title="导入结果" extra={<Tag color="success">导入成功</Tag>}>
          <Space direction="vertical" size={12} style={{ width: "100%" }}>
            <Descriptions column={2}>
              <Descriptions.Item label="项目名称">{importMutation.data.project.name}</Descriptions.Item>
              <Descriptions.Item label="项目编码">{importMutation.data.project.project_code}</Descriptions.Item>
              <Descriptions.Item label="模板来源">{importMutation.data.project.template_name}</Descriptions.Item>
              <Descriptions.Item label="目标类型">{importMutation.data.project.target_type}</Descriptions.Item>
              <Descriptions.Item label="低代码页面">模板专属页面已初始化</Descriptions.Item>
              <Descriptions.Item label="后续链路">可继续编辑、预览、版本、打包与发布</Descriptions.Item>
            </Descriptions>
            <List
              size="small"
              dataSource={importMutation.data.next_actions}
              renderItem={(item) => (
                <List.Item>
                  <Space>
                    <CheckCircleOutlined style={{ color: "#52c41a" }} />
                    <span>{item}</span>
                  </Space>
                </List.Item>
              )}
            />
            <Space>
              <Button type="primary" onClick={() => navigate("/admin/apps/projects")}>
                打开应用项目管理
              </Button>
              <Button onClick={() => navigate(`/ide/editor?projectId=${importMutation.data.project.id}`)}>前往低代码编辑器</Button>
            </Space>
          </Space>
        </ProCard>
      ) : null}
    </Space>
  );
}
