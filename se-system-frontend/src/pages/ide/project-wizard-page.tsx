import {
  ApartmentOutlined,
  MobileOutlined,
  RocketOutlined,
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
import { App, Button, Form, Segmented, Space, Steps, Tag, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";

import { createProject } from "../../services/projects";
import { listTemplates } from "../../services/templates";
import { useAuthStore } from "../../stores/auth-store";
import { useEditorWorkspaceStore } from "../../stores/editor-workspace-store";
import type { AppProjectPayload } from "../../types/api";

interface WizardFormValues {
  target_type: "Web" | "H5";
  template_name?: string;
  name: string;
  project_code: string;
  owner_name: string;
  description?: string;
}

function normalizeProjectCode(value: string) {
  return value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

// 合同第5条：新建项目向导需支持 Web / H5 两种类型应用的创建、配置与预览口径区分。
export function ProjectWizardPage() {
  const { message } = App.useApp();
  const navigate = useNavigate();
  const user = useAuthStore((state) => state.user);
  const setProjectName = useEditorWorkspaceStore((state) => state.setProjectName);
  const setTargetType = useEditorWorkspaceStore((state) => state.setTargetType);
  const [form] = Form.useForm<WizardFormValues>();
  const watchedTemplateName = Form.useWatch("template_name", form);
  const [currentStep, setCurrentStep] = useState(0);
  const [targetType, setCurrentType] = useState<"Web" | "H5">("Web");
  const [draftName, setDraftName] = useState("全屋智能工作台");

  const templatesQuery = useQuery({
    queryKey: ["project-wizard-templates"],
    queryFn: () => listTemplates({}),
  });

  const createMutation = useMutation({
    mutationFn: (payload: AppProjectPayload) => createProject(payload),
    onSuccess: (project) => {
      setProjectName(project.name);
      setTargetType(project.target_type);
      message.success(`已创建${project.target_type}项目“${project.name}”`);
      navigate("/ide/editor");
    },
    onError: () => {
      message.error("创建项目失败，请检查项目编码是否重复");
    },
  });

  const supportedTemplates = useMemo(
    () =>
      (templatesQuery.data?.items ?? []).filter((item) =>
        item.target_types.includes(targetType),
      ),
    [targetType, templatesQuery.data],
  );

  const selectedTemplate = useMemo(
    () =>
      supportedTemplates.find((item) => item.name === watchedTemplateName) ??
      supportedTemplates[0],
    [supportedTemplates, watchedTemplateName],
  );

  const defaultEntryPath = targetType === "H5" ? "/pages/home" : "/";

  useEffect(() => {
    if (supportedTemplates.length === 0) {
      return;
    }

    const currentTemplateName = form.getFieldValue("template_name");
    if (!currentTemplateName) {
      const nextTemplateName = supportedTemplates[0].name;
      form.setFieldValue("template_name", nextTemplateName);
    }
  }, [form, supportedTemplates]);

  const applyTargetType = (value: "Web" | "H5") => {
    setCurrentType(value);
    form.setFieldsValue({
      target_type: value,
      description: `${value} 应用初始化项目`,
      template_name: undefined,
    });
    setCurrentStep(0);
  };

  const handleFinish = async (values: WizardFormValues) => {
    const payload: AppProjectPayload = {
      name: values.name.trim(),
      project_code: normalizeProjectCode(values.project_code),
      target_type: values.target_type,
      status: "draft",
      owner_name: values.owner_name.trim(),
      description: values.description?.trim() ?? "",
      template_name: values.template_name ?? selectedTemplate?.name ?? "",
      module_count: values.target_type === "H5" ? 6 : 10,
      component_count: values.target_type === "H5" ? 18 : 32,
      entry_path: defaultEntryPath,
      latest_version: "v1.0.0",
    };

    await createMutation.mutateAsync(payload);
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard statistic={{ title: "应用类型", value: 2, suffix: "种" }} />
        <StatisticCard statistic={{ title: "默认目标", value: targetType }} />
        <StatisticCard
          statistic={{
            title: "可选模板",
            value: supportedTemplates.length,
            suffix: "个",
          }}
        />
        <StatisticCard statistic={{ title: "单用户项目容量", value: 20, suffix: "个" }} />
      </div>

      <ProCard title="新建项目向导">
        <Typography.Paragraph style={{ marginBottom: 0 }}>
          当前向导用于新建平台产出的 Web 与 H5 应用。Web 适合桌面端控制台与运维工作台，
          H5 适合移动巡检、分享落地页与轻量场景控制页面。
        </Typography.Paragraph>
      </ProCard>

      <Steps
        current={currentStep}
        items={[
          { title: "选择应用类型", description: "确认目标产物是 Web 还是 H5" },
          { title: "填写项目配置", description: "填写项目基础信息与模板" },
          { title: "确认并创建", description: "确认创建结果并进入工作台" },
        ]}
      />

      <div className="project-wizard-layout">
        <ProCard title="目标类型选择" direction="column">
          <Segmented
            block
            value={targetType}
            onChange={(value) => applyTargetType(value as "Web" | "H5")}
            options={[
              { label: "Web 应用", value: "Web", icon: <ApartmentOutlined /> },
              { label: "H5 应用", value: "H5", icon: <MobileOutlined /> },
            ]}
          />

          <div className="wizard-target-grid">
            <button
              type="button"
              className={`wizard-target-card${targetType === "Web" ? " wizard-target-card--active" : ""}`}
              onClick={() => applyTargetType("Web")}
            >
              <div className="wizard-target-card__title">
                <ApartmentOutlined />
                <span>Web 应用</span>
              </div>
              <Typography.Paragraph type="secondary">
                面向桌面控制台、统一管理入口、数据分析与多栏工作台，默认入口为 `/`。
              </Typography.Paragraph>
              <Tag color="blue">适合后台与桌面工作台</Tag>
            </button>

            <button
              type="button"
              className={`wizard-target-card${targetType === "H5" ? " wizard-target-card--active" : ""}`}
              onClick={() => applyTargetType("H5")}
            >
              <div className="wizard-target-card__title">
                <MobileOutlined />
                <span>H5 应用</span>
              </div>
              <Typography.Paragraph type="secondary">
                面向移动巡检、轻量页面与扫码访问场景，默认入口为 `/pages/home`。
              </Typography.Paragraph>
              <Tag color="gold">适合移动端产出与分享场景</Tag>
            </button>
          </div>

          <ProCard title="推荐模板" style={{ marginTop: 16 }}>
            <div className="wizard-template-list">
              {supportedTemplates.slice(0, 3).map((item) => (
                <button
                  key={item.code}
                  type="button"
                  className={`wizard-template-option${selectedTemplate?.code === item.code ? " wizard-template-option--active" : ""}`}
                  onClick={() => form.setFieldValue("template_name", item.name)}
                >
                  <div className="wizard-template-option__head">
                    <Typography.Text strong>{item.name}</Typography.Text>
                    <Tag bordered={false}>{item.category}</Tag>
                  </div>
                  <Typography.Paragraph ellipsis={{ rows: 2 }} type="secondary">
                    {item.summary}
                  </Typography.Paragraph>
                </button>
              ))}
            </div>
          </ProCard>
        </ProCard>

        <ProCard title="项目配置" direction="column">
          <ProForm<WizardFormValues>
            form={form}
            submitter={{
              searchConfig: {
                submitText: "创建项目并进入工作台",
                resetText: "重置配置",
              },
              render: (_, dom) => (
                <div className="wizard-actions">
                  <Button onClick={() => setCurrentStep(0)}>返回类型选择</Button>
                  {dom}
                </div>
              ),
            }}
            initialValues={{
              target_type: targetType,
              name: draftName,
              project_code: normalizeProjectCode(draftName),
              owner_name: user?.display_name ?? "系统管理员",
              template_name: selectedTemplate?.name,
              description: `${targetType} 应用初始化项目`,
            }}
            onValuesChange={(changedValues) => {
              if (changedValues.target_type) {
                setCurrentType(changedValues.target_type as "Web" | "H5");
              }
              if (changedValues.name) {
                const nextName = changedValues.name as string;
                setDraftName(nextName);
              }
              setCurrentStep(1);
            }}
            onFinish={async (values) => {
              setCurrentStep(2);
              await handleFinish(values);
              return true;
            }}
          >
            <ProFormSelect
              name="target_type"
              label="应用类型"
              rules={[{ required: true, message: "请选择应用类型" }]}
              options={[
                { label: "Web 应用", value: "Web" },
                { label: "H5 应用", value: "H5" },
              ]}
            />
            <ProFormText
              name="name"
              label="项目名称"
              placeholder="请输入项目名称"
              rules={[{ required: true, message: "请输入项目名称" }]}
            />
            <ProFormText
              name="project_code"
              label="项目编码"
              placeholder="例如 smart-home-web"
              tooltip="仅支持小写字母、数字和连字符"
              rules={[{ required: true, message: "请输入项目编码" }]}
            />
            <ProFormSelect
              name="template_name"
              label="模板选择"
              options={supportedTemplates.map((item) => ({
                label: item.name,
                value: item.name,
              }))}
              rules={[{ required: true, message: "请选择模板" }]}
            />
            <ProFormText
              name="owner_name"
              label="负责人"
              rules={[{ required: true, message: "请输入负责人" }]}
            />
            <ProFormTextArea
              name="description"
              label="项目说明"
              fieldProps={{ rows: 4, maxLength: 200, showCount: true }}
            />
          </ProForm>
        </ProCard>
      </div>

      <ProCard title="创建预览" extra={<Tag color="purple">目标入口：{defaultEntryPath}</Tag>}>
        <div className="wizard-preview-grid">
          <div className="wizard-preview-item">
            <Typography.Text strong>当前目标</Typography.Text>
            <Typography.Paragraph type="secondary">{targetType === "Web" ? "桌面端工作台 / 管理控制台" : "H5 轻应用 / 移动巡检 / 分享页"}</Typography.Paragraph>
          </div>
          <div className="wizard-preview-item">
            <Typography.Text strong>推荐模板</Typography.Text>
            <Typography.Paragraph type="secondary">{selectedTemplate?.name ?? "请先选择模板"}</Typography.Paragraph>
          </div>
          <div className="wizard-preview-item">
            <Typography.Text strong>默认模块数</Typography.Text>
            <Typography.Paragraph type="secondary">{targetType === "H5" ? "6 个模块" : "10 个模块"}</Typography.Paragraph>
          </div>
          <div className="wizard-preview-item">
            <Typography.Text strong>创建后动作</Typography.Text>
            <Typography.Paragraph type="secondary">自动进入低代码编辑器继续设计与发布流程。</Typography.Paragraph>
          </div>
        </div>

        <Space style={{ marginTop: 16 }}>
          <Button icon={<RocketOutlined />} type="primary" onClick={() => navigate("/ide/editor")}>
            先查看低代码编辑器
          </Button>
          <Button onClick={() => navigate("/ide/templates")}>查看模板库</Button>
        </Space>
      </ProCard>
    </Space>
  );
}
