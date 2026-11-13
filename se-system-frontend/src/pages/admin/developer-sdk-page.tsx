import {
  AppstoreOutlined,
  CloudDownloadOutlined,
  CopyOutlined,
  LinkOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
import JSZip from "jszip";
import {
  App,
  Button,
  Descriptions,
  Segmented,
  Space,
  Tag,
  Typography,
} from "antd";
import { useMemo, useState } from "react";

import { CodePreview } from "../../components/common/code-preview";
import jsQuickstart from "../../content/sdk-packages/javascript/examples/quickstart.mjs?raw";
import jsPackageJson from "../../content/sdk-packages/javascript/package.json?raw";
import jsReadme from "../../content/sdk-packages/javascript/README.md?raw";
import jsIndexDts from "../../content/sdk-packages/javascript/src/index.d.ts?raw";
import jsIndex from "../../content/sdk-packages/javascript/src/index.js?raw";
import pyQuickstart from "../../content/sdk-packages/python/examples/quickstart.py?raw";
import pyProjectToml from "../../content/sdk-packages/python/pyproject.toml?raw";
import pyReadme from "../../content/sdk-packages/python/README.md?raw";
import pyInit from "../../content/sdk-packages/python/smart_home_sdk/__init__.py?raw";
import pyClient from "../../content/sdk-packages/python/smart_home_sdk/client.py?raw";
import { copyTextToClipboard } from "../../lib/clipboard";

type SdkLanguage = "JavaScript" | "Python";
type SdkCodeLanguage = "javascript" | "python";

interface SdkPackageSpec {
  language: SdkLanguage;
  codeLanguage: SdkCodeLanguage;
  packageName: string;
  version: string;
  runtime: string;
  installCommand: string;
  quickStartTitle: string;
  quickStartCode: string;
  capabilities: string[];
  artifactName: string;
  artifactRoot: string;
  artifactFiles: Array<{
    path: string;
    content: string;
  }>;
}

const sdkPackages: SdkPackageSpec[] = [
  {
    language: "JavaScript",
    codeLanguage: "javascript",
    packageName: "@smart-home/sdk",
    version: "v1.2.0",
    runtime: "Node.js 20+ / 浏览器 fetch",
    installCommand: "npm install ./smart-home-sdk-js",
    quickStartTitle: "JavaScript 快速接入",
    quickStartCode: jsQuickstart,
    capabilities: [
      "认证鉴权",
      "设备列表",
      "设备控制",
      "数据查询",
      "应用发布查询",
      "审计日志查询",
    ],
    artifactName: "smart-home-sdk-js.zip",
    artifactRoot: "smart-home-sdk-js",
    artifactFiles: [
      { path: "package.json", content: jsPackageJson },
      { path: "README.md", content: jsReadme },
      { path: "src/index.js", content: jsIndex },
      { path: "src/index.d.ts", content: jsIndexDts },
      { path: "examples/quickstart.mjs", content: jsQuickstart },
    ],
  },
  {
    language: "Python",
    codeLanguage: "python",
    packageName: "smart-home-sdk",
    version: "v1.2.0",
    runtime: "Python 3.11+ / requests",
    installCommand: "pip install ./smart-home-sdk-python",
    quickStartTitle: "Python 快速接入",
    quickStartCode: pyQuickstart,
    capabilities: [
      "认证鉴权",
      "设备列表",
      "设备控制",
      "数据查询",
      "应用发布查询",
      "审计日志查询",
    ],
    artifactName: "smart-home-sdk-python.zip",
    artifactRoot: "smart-home-sdk-python",
    artifactFiles: [
      { path: "pyproject.toml", content: pyProjectToml },
      { path: "README.md", content: pyReadme },
      { path: "smart_home_sdk/__init__.py", content: pyInit },
      { path: "smart_home_sdk/client.py", content: pyClient },
      { path: "examples/quickstart.py", content: pyQuickstart },
    ],
  },
];

async function downloadSdkPackage(spec: SdkPackageSpec) {
  const zip = new JSZip();
  const root = zip.folder(spec.artifactRoot);
  if (!root) {
    throw new Error("SDK 源码包初始化失败");
  }

  spec.artifactFiles.forEach((file) => {
    root.file(file.path, file.content);
  });

  const blob = await zip.generateAsync({ type: "blob" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = spec.artifactName;
  anchor.click();
  URL.revokeObjectURL(url);
}

// 合同第39条：多语言 SDK 页面必须至少展示 JavaScript 与 Python 两种语言的接入方式与下载入口。
export function DeveloperSdkPage() {
  const { message } = App.useApp();
  const [language, setLanguage] = useState<SdkLanguage>("JavaScript");
  const [downloading, setDownloading] = useState(false);

  const currentSpec = useMemo(
    () =>
      sdkPackages.find((item) => item.language === language) ?? sdkPackages[0],
    [language],
  );

  const handleCopy = async (value: string, successText: string) => {
    const copied = await copyTextToClipboard(value);
    if (copied) {
      message.success(successText);
      return;
    }

    message.error("复制失败，请手动选择内容");
  };

  const handleDownload = async () => {
    try {
      setDownloading(true);
      await downloadSdkPackage(currentSpec);
      message.success(`${currentSpec.language} SDK 源码包已生成`);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "SDK 源码包下载失败";
      message.error(errorMessage);
    } finally {
      setDownloading(false);
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "SDK 语言数量",
            value: sdkPackages.length,
            suffix: "种",
          }}
        />
        <StatisticCard
          statistic={{
            title: "当前语言",
            value: language,
            description: "JavaScript / Python",
          }}
        />
        <StatisticCard
          statistic={{
            title: "能力说明",
            value: "本地包",
            description: "可安装源码包与最小示例",
          }}
        />
      </div>

      <ProCard
        title="SDK 语言选择"
        extra={
          <Tag color="blue">
            本地源码包覆盖 JavaScript + Python
          </Tag>
        }
      >
        <Segmented<SdkLanguage>
          block
          options={["JavaScript", "Python"]}
          value={language}
          onChange={(value) => setLanguage(value)}
        />
      </ProCard>

      <ProCard split="vertical" gutter={16}>
        <ProCard colSpan="38%" title="SDK 包信息">
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions
              className="sdk-description"
              bordered
              column={1}
              size="small"
              items={[
                {
                  key: "package",
                  label: "SDK 包名",
                  children: (
                    <Space size={8}>
                      <Typography.Text code>
                        {currentSpec.packageName}
                      </Typography.Text>
                      <Button
                        size="small"
                        type="link"
                        icon={<CopyOutlined />}
                        onClick={() =>
                          void handleCopy(
                            currentSpec.packageName,
                            "SDK 包名已复制",
                          )
                        }
                      />
                    </Space>
                  ),
                },
                {
                  key: "version",
                  label: "当前版本",
                  children: currentSpec.version,
                },
                {
                  key: "runtime",
                  label: "运行环境",
                  children: currentSpec.runtime,
                },
                {
                  key: "install",
                  label: "本地安装",
                  children: (
                    <Space size={8}>
                      <Typography.Text code>
                        {currentSpec.installCommand}
                      </Typography.Text>
                      <Button
                        size="small"
                        type="link"
                        icon={<CopyOutlined />}
                        onClick={() =>
                          void handleCopy(
                            currentSpec.installCommand,
                            "安装命令已复制",
                          )
                        }
                      />
                    </Space>
                  ),
                },
              ]}
            />

            <div className="sdk-capability-list">
              <Typography.Text strong>能力覆盖</Typography.Text>
              <div className="table-tag-list">
                {currentSpec.capabilities.map((item) => (
                  <Tag key={item}>{item}</Tag>
                ))}
              </div>
            </div>

            <Space wrap>
              <Button
                type="primary"
                icon={<CloudDownloadOutlined />}
                loading={downloading}
                onClick={() => void handleDownload()}
              >
                下载 {currentSpec.language} 源码包
              </Button>
              <Button
                icon={<CopyOutlined />}
                onClick={() =>
                  void handleCopy(
                    currentSpec.quickStartCode,
                    "快速接入代码已复制",
                  )
                }
              >
                复制接入代码
              </Button>
            </Space>
          </Space>
        </ProCard>

        <ProCard
          colSpan="62%"
          title={currentSpec.quickStartTitle}
          extra={
            <Space size={8}>
              <Tag icon={<AppstoreOutlined />} color="processing">
                本地 SDK 示例
              </Tag>
              <Tag icon={<LinkOutlined />}>未发布到公共仓库</Tag>
            </Space>
          }
        >
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              当前页面提供 {currentSpec.language} SDK 本地源码包、可安装说明与最小运行示例。
              源码包直接调用现有 /api/v1 接口，未发布到 npm / pip 公共仓库。
            </Typography.Paragraph>
            <CodePreview
              title="快速接入代码"
              code={currentSpec.quickStartCode}
              language={currentSpec.codeLanguage}
              minHeight={260}
              maxHeight={520}
            />
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  );
}
