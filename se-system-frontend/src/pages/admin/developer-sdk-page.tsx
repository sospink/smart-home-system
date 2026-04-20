import {
  AppstoreOutlined,
  CloudDownloadOutlined,
  CopyOutlined,
  LinkOutlined,
} from "@ant-design/icons";
import { ProCard, StatisticCard } from "@ant-design/pro-components";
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

type SdkLanguage = "JavaScript" | "Python";

interface SdkPackageSpec {
  language: SdkLanguage;
  packageName: string;
  version: string;
  runtime: string;
  installCommand: string;
  quickStartTitle: string;
  quickStartCode: string;
  capabilities: string[];
  artifactName: string;
  artifactContent: string;
}

const sdkPackages: SdkPackageSpec[] = [
  {
    language: "JavaScript",
    packageName: "@smart-home/sdk",
    version: "v1.2.0",
    runtime: "Node.js 20+ / 浏览器",
    installCommand: "npm install @smart-home/sdk",
    quickStartTitle: "JavaScript 快速接入",
    quickStartCode: `import { SmartHomeClient } from "@smart-home/sdk";

const client = new SmartHomeClient({
  baseURL: "https://api.smart-home.local/api/v1",
  accessToken: "your-access-token",
});

async function bootstrap() {
  const devices = await client.devices.list({ page: 1, pageSize: 20 });
  console.log("设备数量", devices.total);

  await client.devices.control(1, {
    action: "toggle",
    operator: "developer-demo",
  });
}

bootstrap();`,
    capabilities: [
      "认证鉴权",
      "设备列表",
      "设备控制",
      "应用发布查询",
      "审计日志查询",
    ],
    artifactName: "smart-home-sdk-javascript.ts",
    artifactContent: `export class SmartHomeClient {
  constructor(private readonly options: { baseURL: string; accessToken: string }) {}

  async request(path: string, init: RequestInit = {}) {
    return fetch(\`\${this.options.baseURL}\${path}\`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        Authorization: \`Bearer \${this.options.accessToken}\`,
        ...(init.headers || {}),
      },
    }).then((response) => response.json());
  }

  devices = {
    list: (params: { page: number; pageSize: number }) =>
      this.request(\`/devices?page=\${params.page}&pageSize=\${params.pageSize}\`),
    control: (deviceId: number, payload: { action: string; operator: string }) =>
      this.request(\`/devices/\${deviceId}/control\`, {
        method: "POST",
        body: JSON.stringify(payload),
      }),
  };
}
`,
  },
  {
    language: "Python",
    packageName: "smart-home-sdk",
    version: "v1.2.0",
    runtime: "Python 3.11+",
    installCommand: "pip install smart-home-sdk",
    quickStartTitle: "Python 快速接入",
    quickStartCode: `from smart_home_sdk import SmartHomeClient

client = SmartHomeClient(
    base_url="https://api.smart-home.local/api/v1",
    access_token="your-access-token",
)

devices = client.devices.list(page=1, page_size=20)
print("设备数量", devices["total"])

client.devices.control(
    device_id=1,
    action="toggle",
    operator="developer-demo",
)`,
    capabilities: [
      "认证鉴权",
      "设备列表",
      "设备控制",
      "数据查询",
      "应用发布查询",
    ],
    artifactName: "smart_home_sdk_python.py",
    artifactContent: `import requests


class SmartHomeClient:
    def __init__(self, base_url: str, access_token: str) -> None:
        self.base_url = base_url.rstrip("/")
        self.access_token = access_token

    def _request(self, path: str, method: str = "GET", **kwargs):
        headers = kwargs.pop("headers", {})
        headers.update(
            {
                "Content-Type": "application/json",
                "Authorization": f"Bearer {self.access_token}",
            }
        )
        response = requests.request(method, f"{self.base_url}{path}", headers=headers, **kwargs)
        response.raise_for_status()
        return response.json()

    class devices:
        @staticmethod
        def list(page: int, page_size: int):
            raise NotImplementedError("请在应用中基于客户端实例封装 list 调用")
`,
  },
];

function downloadArtifact(fileName: string, content: string) {
  const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = fileName;
  anchor.click();
  URL.revokeObjectURL(url);
}

// 合同第39条：多语言 SDK 页面必须至少展示 JavaScript 与 Python 两种语言的接入方式与下载入口。
export function DeveloperSdkPage() {
  const { message } = App.useApp();
  const [language, setLanguage] = useState<SdkLanguage>("JavaScript");

  const currentSpec = useMemo(
    () =>
      sdkPackages.find((item) => item.language === language) ?? sdkPackages[0],
    [language],
  );

  const handleCopy = async (value: string, successText: string) => {
    await navigator.clipboard.writeText(value);
    message.success(successText);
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
            value: "双语言",
            description: "多语言 SDK 与下载入口",
          }}
        />
      </div>

      <ProCard
        title="SDK 语言选择"
        extra={
          <Tag color="blue" bordered={false}>
            至少覆盖 JavaScript + Python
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
                  label: "安装命令",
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
                onClick={() =>
                  downloadArtifact(
                    currentSpec.artifactName,
                    currentSpec.artifactContent,
                  )
                }
              >
                下载 {currentSpec.language} SDK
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
                SDK 接入示例
              </Tag>
              <Tag icon={<LinkOutlined />}>支持直接下载</Tag>
            </Space>
          }
        >
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
              当前页面用于展示 {currentSpec.language} SDK
              的安装方式、快速接入流程与示例代码， 支持现场直接下载 SDK
              示例文件并复制接入代码。
            </Typography.Paragraph>
            <CodePreview title="快速接入代码" code={currentSpec.quickStartCode} minHeight={260} maxHeight={520} />
          </Space>
        </ProCard>
      </ProCard>
    </Space>
  );
}
