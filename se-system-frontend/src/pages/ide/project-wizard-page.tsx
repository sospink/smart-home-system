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
import { Alert, App, Button, Descriptions, Form, Segmented, Space, Steps, Tag, Typography } from "antd";
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { useNavigate } from "react-router-dom";

import { getRequestErrorDescription } from "../../lib/request";
import {
  getPlatformConnectivitySnapshot,
  subscribePlatformConnectivity,
} from "../../lib/platform-connectivity";
import { importTemplate, listTemplates } from "../../services/templates";
import { useActiveProjectStore } from "../../stores/active-project-store";
import { useAuthStore } from "../../stores/auth-store";

interface WizardFormValues {
  target_type: "Web" | "H5";
  template_code?: string;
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
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId);
  const [form] = Form.useForm<WizardFormValues>();
  const hasInitializedForm = useRef(false);
  const watchedTemplateCode = Form.useWatch("template_code", form);
  const [currentStep, setCurrentStep] = useState(0);
  const [targetType, setCurrentType] = useState<"Web" | "H5">("Web");
  const connectivity = useSyncExternalStore(
    subscribePlatformConnectivity,
    getPlatformConnectivitySnapshot,
    getPlatformConnectivitySnapshot,
  );
  const platformReachable = connectivity.browserOnline && connectivity.backendReachable;

  const templatesQuery = useQuery({
    queryKey: ["project-wizard-templates"],
    queryFn: () => listTemplates({}),
    enabled: platformReachable,
  });

  const createMutation = useMutation({
    mutationFn: ({ templateCode, values }: { templateCode: string; values: WizardFormValues }) =>
      importTemplate(templateCode, {
        project_name: values.name.trim(),
        project_code: normalizeProjectCode(values.project_code),
        target_type: values.target_type,
        owner_name: values.owner_name.trim(),
        description: values.description?.trim() ?? "",
      }),
    onSuccess: ({ project }) => {
      setActiveProjectId(project.id);
      message.success(`已创建${project.target_type}项目“${project.name}”`);
      navigate(`/ide/editor?projectId=${project.id}`);
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, "创建项目失败，请检查项目配置后重试"));
    },
  });

  const supportedTemplates = useMemo(
    () =>
      (platformReachable && !templatesQuery.isError ? templatesQuery.data?.items ?? [] : []).filter((item) =>
        item.target_types.includes(targetType),
      ),
    [platformReachable, targetType, templatesQuery.data, templatesQuery.isError],
  );

  const selectedTemplate = useMemo(
    () =>
      supportedTemplates.find((item) => item.code === watchedTemplateCode) ??
      supportedTemplates[0],
    [supportedTemplates, watchedTemplateCode],
  );

  const defaultEntryPath = targetType === "H5" ? "/pages/home" : "/";
  const targetTypeMeta = targetType === "H5"
    ? {
      icon: <MobileOutlined />,
      title: "H5 应用",
      description: "面向移动巡检、轻量页面与扫码访问场景，适合移动端产出与分享。",
      tag: "移动端 / 分享",
      tagColor: "gold",
    }
    : {
      icon: <ApartmentOutlined />,
      title: "Web 应用",
      description: "面向桌面控制台、统一管理入口、数据分析与多栏工作台。",
      tag: "后台 / 桌面",
      tagColor: "blue",
    };

  useEffect(() => {
    if (hasInitializedForm.current) {
      return;
    }

    hasInitializedForm.current = true;
    form.setFieldsValue({
      target_type: "Web",
      name: "全屋智能工作台",
      project_code: "smart-home-workbench",
      owner_name: user?.display_name ?? "系统管理员",
      description: "Web 应用初始化项目",
    });
  }, [form, user?.display_name]);

  useEffect(() => {
    if (supportedTemplates.length === 0) {
      return;
    }

    const currentTemplateCode = form.getFieldValue("template_code");
    if (!supportedTemplates.some((item) => item.code === currentTemplateCode)) {
      form.setFieldsValue({ template_code: supportedTemplates[0].code });
    }
  }, [form, supportedTemplates]);

  const applyTargetType = (value: "Web" | "H5") => {
    setCurrentType(value);
    form.setFieldsValue({
      target_type: value,
      description: `${value} 应用初始化项目`,
      template_code: undefined,
    });
    setCurrentStep(0);
  };

  const resetWizardForm = () => {
    const initialName = "全屋智能工作台";
    const initialTemplate = (templatesQuery.data?.items ?? []).find((item) => item.target_types.includes("Web"));
    setCurrentType("Web");
    setCurrentStep(0);
    form.setFieldsValue({
      target_type: "Web",
      name: initialName,
      project_code: "smart-home-workbench",
      owner_name: user?.display_name ?? "系统管理员",
      template_code: initialTemplate?.code,
      description: "Web 应用初始化项目",
    });
  };

  const handleFinish = async (values: WizardFormValues) => {
    if (!platformReachable) {
      message.warning("平台服务暂不可达，当前无法创建应用项目");
      return false;
    }
    const templateCode = values.template_code ?? selectedTemplate?.code;
    if (!templateCode) {
      message.error("当前应用类型暂无可用模板");
      return false;
    }

    await createMutation.mutateAsync({ templateCode, values });
    return true;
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
        <StatisticCard statistic={{ title: "创建方式", value: "模板导入", description: "项目与页面结构同步落库" }} />
      </div>

      {templatesQuery.isError ? (
        <Alert
          showIcon
          type="error"
          message="应用模板加载失败"
          description={getRequestErrorDescription(templatesQuery.error, "当前无法读取应用模板，请稍后重试。")}
          action={<Button onClick={() => void templatesQuery.refetch()}>重新加载</Button>}
        />
      ) : null}

      {!platformReachable ? (
        <Alert
          showIcon
          type="warning"
          message="平台服务暂不可达"
          description="模板清单和项目创建已暂停，服务恢复后会自动重新加载。"
        />
      ) : null}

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

          <div className="wizard-type-summary">
            <div className="wizard-type-summary__icon">{targetTypeMeta.icon}</div>
            <div className="wizard-type-summary__content">
              <Typography.Text strong>{targetTypeMeta.title}</Typography.Text>
              <Typography.Paragraph type="secondary">
                {targetTypeMeta.description}
              </Typography.Paragraph>
            </div>
            <Space direction="vertical" size={4} align="end">
              <Tag color={targetTypeMeta.tagColor}>{targetTypeMeta.tag}</Tag>
              <Typography.Text type="secondary">入口：{defaultEntryPath}</Typography.Text>
            </Space>
          </div>

          <div className="wizard-section-title">
            <Typography.Text strong>推荐模板</Typography.Text>
            <Typography.Text type="secondary">点击模板会同步到右侧配置表单</Typography.Text>
          </div>

          <div className="wizard-template-list wizard-template-list--compact">
            {supportedTemplates.slice(0, 3).map((item) => (
              <button
                key={item.code}
                type="button"
                className={`wizard-template-row${selectedTemplate?.code === item.code ? " wizard-template-row--active" : ""}`}
                onClick={() => form.setFieldsValue({ template_code: item.code })}
              >
                <div className="wizard-template-row__head">
                  <Typography.Text strong ellipsis={{ tooltip: item.name }}>{item.name}</Typography.Text>
                  <Tag bordered={false}>{item.category}</Tag>
                </div>
                <Typography.Paragraph ellipsis={{ rows: 2 }} type="secondary">
                  {item.summary}
                </Typography.Paragraph>
              </button>
            ))}
          </div>
        </ProCard>

        <ProCard title="项目配置" direction="column">
          <ProForm<WizardFormValues>
            form={form}
            submitter={{
              searchConfig: {
                submitText: "创建项目并进入工作台",
                resetText: "重置配置",
              },
              render: () => (
                <div className="wizard-actions">
                  <Button onClick={() => setCurrentStep(0)}>返回类型选择</Button>
                  <Button onClick={resetWizardForm}>重置配置</Button>
                  <Button type="primary" htmlType="submit" disabled={!platformReachable || templatesQuery.isError} loading={createMutation.isPending}>
                    创建项目并进入工作台
                  </Button>
                </div>
              ),
            }}
            onValuesChange={(changedValues) => {
              if (changedValues.target_type) {
                setCurrentType(changedValues.target_type as "Web" | "H5");
              }
              if (changedValues.name) {
                form.setFieldsValue({ project_code: normalizeProjectCode(changedValues.name as string) });
              }
              setCurrentStep(1);
            }}
            onFinish={async (values) => {
              setCurrentStep(2);
              return handleFinish(values);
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
              name="template_code"
              label="模板选择"
              options={supportedTemplates.map((item) => ({
                label: item.name,
                value: item.code,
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
        <Descriptions
          size="small"
          column={4}
          items={[
            {
              key: "target",
              label: "当前目标",
              children: targetType === "Web" ? "桌面端工作台 / 管理控制台" : "H5 轻应用 / 移动巡检 / 分享页",
            },
            {
              key: "template",
              label: "推荐模板",
              children: selectedTemplate?.name ?? "请先选择模板",
            },
            {
              key: "modules",
              label: "默认页面结构",
              children: selectedTemplate
                ? `${selectedTemplate.modules.length} 个业务模块，组件按实际画布统计`
                : "创建后按实际画布统计",
            },
            {
              key: "next",
              label: "创建后动作",
              children: "自动进入低代码编辑器继续设计与发布流程",
            },
          ]}
        />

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
