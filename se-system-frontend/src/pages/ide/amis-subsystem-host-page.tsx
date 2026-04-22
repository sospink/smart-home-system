import {
  ExportOutlined,
  EyeOutlined,
  ReloadOutlined,
  RedoOutlined,
  RocketOutlined,
} from "@ant-design/icons";
import { ProCard } from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { App, Button, Empty, Select, Skeleton, Space } from "antd";
import { useEffect, useMemo, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";

import { getRequestErrorDescription } from "../../lib/request";
import { createAmisSSOTicket, getAmisProjectPage, resetAmisProjectPage } from "../../services/amis";
import { listProjects } from "../../services/projects";
import { useActiveProjectStore } from "../../stores/active-project-store";

type AmisHostMode = "editor" | "preview";

interface AmisSubsystemHostPageProps {
  mode: AmisHostMode;
}

const amisEditorBaseUrl =
  import.meta.env.VITE_AMIS_EDITOR_URL ??
  (import.meta.env.DEV ? "http://localhost:18083" : "/amis-editor");

function buildEmbeddedUrl(mode: AmisHostMode, projectId: number, ticket: string, embed = false) {
  const redirectSearchParams = new URLSearchParams({
    projectId: String(projectId),
  });

  if (embed) {
    redirectSearchParams.set("embed", "1");
  }

  const redirectPath = `/${mode}?${redirectSearchParams.toString()}`;
  return `${amisEditorBaseUrl}/#/sso?ticket=${encodeURIComponent(ticket)}&redirect=${encodeURIComponent(redirectPath)}`;
}

function getModeLabel(mode: AmisHostMode) {
  return mode === "editor" ? "编辑器" : "预览";
}

// 合同第25条、第28条：主平台需保留低代码编辑与实时预览入口，并在页面内展示可截图的子系统视图。
export function AmisSubsystemHostPage({ mode }: AmisSubsystemHostPageProps) {
  const { message } = App.useApp();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const [embeddedUrl, setEmbeddedUrl] = useState("");
  const [frameLoading, setFrameLoading] = useState(false);
  const requestedProjectId = Number(searchParams.get("projectId") ?? "0");
  const activeProjectId = useActiveProjectStore((state) => state.activeProjectId);
  const setActiveProjectId = useActiveProjectStore((state) => state.setActiveProjectId);

  const latestProjectQuery = useQuery({
    queryKey: ["amis-latest-project"],
    queryFn: () => listProjects({ page: 1, pageSize: 1 }),
    enabled: requestedProjectId <= 0 && !activeProjectId,
  });

  const projectOptionsQuery = useQuery({
    queryKey: ["amis-project-options"],
    queryFn: () => listProjects({ page: 1, pageSize: 100 }),
  });

  const effectiveProjectId = useMemo(() => {
    if (requestedProjectId > 0) {
      return requestedProjectId;
    }

    if (activeProjectId && activeProjectId > 0) {
      return activeProjectId;
    }

    return latestProjectQuery.data?.items?.[0]?.id ?? 0;
  }, [activeProjectId, latestProjectQuery.data?.items, requestedProjectId]);

  const projectOptions = useMemo(
    () =>
      (projectOptionsQuery.data?.items ?? []).map((item) => ({
        label: `${item.name}（${item.project_code}）`,
        value: item.id,
      })),
    [projectOptionsQuery.data?.items],
  );

  const projectPageQuery = useQuery({
    queryKey: ["amis-project-page", effectiveProjectId],
    queryFn: () => getAmisProjectPage(effectiveProjectId),
    enabled: effectiveProjectId > 0,
  });

  const resetMutation = useMutation({
    mutationFn: (projectId: number) => resetAmisProjectPage(projectId),
    onSuccess: () => {
      message.success("已恢复默认 Amis 页面");
      void queryClient.invalidateQueries({ queryKey: ["amis-project-page", effectiveProjectId] });
      void refreshEmbeddedFrame();
    },
    onError: (error) => {
      message.error(getRequestErrorDescription(error, "恢复默认 Amis 页面失败"));
    },
  });

  const isEditorMode = mode === "editor";

  useEffect(() => {
    if (requestedProjectId <= 0 && effectiveProjectId > 0) {
      setSearchParams({ projectId: String(effectiveProjectId) }, { replace: true });
    }
  }, [effectiveProjectId, requestedProjectId, setSearchParams]);

  useEffect(() => {
    if (effectiveProjectId > 0) {
      setActiveProjectId(effectiveProjectId);
    }
  }, [effectiveProjectId, setActiveProjectId]);

  useEffect(() => {
    if (effectiveProjectId <= 0) {
      return;
    }

    void refreshEmbeddedFrame();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [effectiveProjectId, mode]);

  useEffect(() => {
    const handleMessage = (event: MessageEvent) => {
      if (!event.data || typeof event.data !== "object") {
        return;
      }

      const payload = event.data as { type?: string; projectId?: number };
      if (payload.projectId !== effectiveProjectId) {
        return;
      }

      if (payload.type === "amis-page-saved" || payload.type === "amis-page-reset") {
        void queryClient.invalidateQueries({ queryKey: ["amis-project-page", effectiveProjectId] });
      }
    };

    window.addEventListener("message", handleMessage);
    return () => window.removeEventListener("message", handleMessage);
  }, [effectiveProjectId, queryClient]);

  async function refreshEmbeddedFrame() {
    if (effectiveProjectId <= 0) {
      return;
    }

    try {
      setFrameLoading(true);
      const ticket = await createAmisSSOTicket();
      setEmbeddedUrl(buildEmbeddedUrl(mode, effectiveProjectId, ticket.ticket, true));
    } catch (error) {
      message.error(getRequestErrorDescription(error, "生成 Amis 子系统访问票据失败"));
    } finally {
      setFrameLoading(false);
    }
  }

  async function openInNewTab() {
    if (effectiveProjectId <= 0) {
      return;
    }

    try {
      const ticket = await createAmisSSOTicket();
      window.open(buildEmbeddedUrl(mode, effectiveProjectId, ticket.ticket), "_blank", "noopener,noreferrer");
    } catch (error) {
      message.error(getRequestErrorDescription(error, "打开完整 Amis 子系统失败"));
    }
  }

  function switchProject(projectId: number) {
    setActiveProjectId(projectId);
    setSearchParams({ projectId: String(projectId) }, { replace: true });
  }

  if (latestProjectQuery.isLoading && requestedProjectId <= 0) {
    return <Skeleton active />;
  }

  if (!effectiveProjectId) {
    return (
      <Empty
        description="当前还没有可绑定的应用项目"
        image={Empty.PRESENTED_IMAGE_SIMPLE}
      >
        <Space>
          <Button type="primary" onClick={() => navigate("/ide/projects/new")}>
            新建应用项目
          </Button>
          <Button onClick={() => navigate("/admin/apps/projects")}>打开应用项目管理</Button>
        </Space>
      </Empty>
    );
  }

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      {projectPageQuery.isError ? (
        <div style={{ color: "#ff4d4f" }}>
          {getRequestErrorDescription(projectPageQuery.error, "当前无法读取项目绑定的 Amis 页面")}
        </div>
      ) : null}

      <ProCard
        title={isEditorMode ? "Amis 内嵌编辑器视图" : "Amis 内嵌预览视图"}
        extra={(
          <Space size={[8, 8]} wrap>
            <Select
              style={{ width: 260 }}
              loading={projectOptionsQuery.isLoading}
              value={effectiveProjectId || undefined}
              options={projectOptions}
              placeholder="切换应用项目"
              onChange={switchProject}
            />
            <Button icon={<EyeOutlined />} onClick={() => navigate(`/ide/preview?projectId=${effectiveProjectId}`)}>
              实时预览
            </Button>
            <Button icon={<RocketOutlined />} onClick={() => navigate(`/ide/publish?projectId=${effectiveProjectId}`)}>
              发布与分享
            </Button>
            <Button type="primary" icon={<ExportOutlined />} onClick={() => void openInNewTab()}>
              新标签打开完整{getModeLabel(mode)}
            </Button>
            <Button icon={<ReloadOutlined />} loading={frameLoading} onClick={() => void refreshEmbeddedFrame()}>
              刷新内嵌视图
            </Button>
            {isEditorMode ? (
              <Button
                icon={<RedoOutlined />}
                loading={resetMutation.isPending}
                onClick={() => resetMutation.mutate(effectiveProjectId)}
              >
                恢复默认页面
              </Button>
            ) : (
              <Button icon={<EyeOutlined />} onClick={() => navigate(`/ide/editor?projectId=${effectiveProjectId}`)}>
                返回低代码编辑器
              </Button>
            )}
            <Button onClick={() => navigate("/admin/apps/projects")}>打开应用项目管理</Button>
          </Space>
        )}
      >
        {embeddedUrl ? (
          <div className="puck-editor-shell" style={{ minHeight: 820 }}>
            <iframe
              title={`amis-${mode}`}
              src={embeddedUrl}
              style={{ width: "100%", minHeight: 820, border: 0, borderRadius: 8, background: "#fff" }}
              onLoad={() => setFrameLoading(false)}
            />
          </div>
        ) : (
          <Skeleton active paragraph={{ rows: 8 }} />
        )}
      </ProCard>
    </Space>
  );
}
