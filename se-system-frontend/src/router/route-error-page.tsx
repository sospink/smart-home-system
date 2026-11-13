import { HomeOutlined, ReloadOutlined } from "@ant-design/icons";
import { Button, Result, Space, Typography } from "antd";
import { isRouteErrorResponse, useNavigate, useRouteError } from "react-router-dom";

function routeErrorDescription(error: unknown) {
  if (isRouteErrorResponse(error)) {
    if (error.status === 404) {
      return "当前页面不存在或入口已调整。";
    }

    return `页面请求失败（HTTP ${error.status}），请重新加载后重试。`;
  }

  if (error instanceof Error) {
    const message = error.message.toLowerCase();
    if (
      message.includes("dynamically imported module") ||
      message.includes("chunkloaderror") ||
      message.includes("loading chunk")
    ) {
      return "页面资源可能已更新或暂时加载失败，请重新加载获取最新版本。";
    }
  }

  return "页面运行时遇到异常，已停止当前页面渲染以保护其它功能。";
}

export function RouteErrorPage() {
  const navigate = useNavigate();
  const error = useRouteError();

  return (
    <div className="route-error-page">
      <Result
        status="error"
        title="当前页面加载失败"
        subTitle={routeErrorDescription(error)}
        extra={(
          <Space wrap>
            <Button
              type="primary"
              icon={<ReloadOutlined />}
              onClick={() => window.location.reload()}
            >
              重新加载页面
            </Button>
            <Button
              icon={<HomeOutlined />}
              onClick={() => navigate("/admin/dashboard", { replace: true })}
            >
              返回管理控制台
            </Button>
          </Space>
        )}
      >
        <Typography.Text type="secondary">
          当前登录状态与工作空间不会因页面异常被主动清除。
        </Typography.Text>
      </Result>
    </div>
  );
}
