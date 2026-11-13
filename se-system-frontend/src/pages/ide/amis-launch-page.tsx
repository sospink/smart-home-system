import { Button, Result, Spin } from "antd";
import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";

import { buildAmisRedirectUrl, type AmisLaunchMode } from "../../lib/amis-links";
import { getRequestErrorDescription } from "../../lib/request";
import { createAmisSSOTicket } from "../../services/amis";

function resolveLaunchMode(value: string | null): AmisLaunchMode {
  return value === "preview" ? "preview" : "editor";
}

// 合同第25条、第28条：独立启动页负责可靠完成主平台到 Amis 编辑器/预览的单点登录跳转。
export function AmisLaunchPage() {
  const [searchParams] = useSearchParams();
  const [error, setError] = useState("");
  const launchStartedRef = useRef(false);
  const mode = resolveLaunchMode(searchParams.get("mode"));
  const projectId = Number(searchParams.get("projectId") ?? "0");

  const launch = useCallback(async () => {
    if (launchStartedRef.current) {
      return;
    }

    if (!Number.isInteger(projectId) || projectId <= 0) {
      setError("应用项目参数无效，请返回主平台重新选择项目");
      return;
    }

    launchStartedRef.current = true;
    setError("");
    try {
      const ticket = await createAmisSSOTicket();
      window.location.replace(buildAmisRedirectUrl(mode, projectId, ticket.ticket));
    } catch (reason) {
      launchStartedRef.current = false;
      setError(getRequestErrorDescription(reason, "打开低代码工作台失败"));
    }
  }, [mode, projectId]);

  useEffect(() => {
    void launch();
  }, [launch]);

  if (error) {
    return (
      <Result
        status="error"
        title="低代码工作台暂时无法打开"
        subTitle={error}
        extra={<Button type="primary" onClick={() => void launch()}>重新尝试</Button>}
      />
    );
  }

  return <Spin fullscreen size="large" tip="正在进入低代码工作台" />;
}
