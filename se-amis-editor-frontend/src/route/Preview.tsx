import React, {useEffect, useMemo, useState} from 'react';
import {render as amisRender, toast} from 'amis';
import {RouteComponentProps} from 'react-router-dom';

import {
  AmisProjectPageResult,
  AmisSessionResult,
  amisSessionExpiredEvent,
  getProjectPage,
  getSession,
  restoreAmisTokenFromSearch
} from '../api';
import '../custom/smart-home';
import {usePlatformConnectivity} from '../use-platform-connectivity';

interface PreviewProps extends RouteComponentProps {
  amisEnv: any;
}

export default function PreviewPage({history, location, amisEnv}: PreviewProps) {
  const searchParams = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const amisToken = useMemo(() => restoreAmisTokenFromSearch(searchParams), [searchParams]);
  const projectId = Number(searchParams.get('projectId') || '0');
  const embed = searchParams.get('embed') === '1';
  const [session, setSession] = useState<AmisSessionResult | null>(null);
  const [page, setPage] = useState<AmisProjectPageResult | null>(null);
  const [schema, setSchema] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const connectivity = usePlatformConnectivity(Boolean(session && page && schema));

  useEffect(() => {
    const handleSessionExpired = () => {
      setError('当前会话已过期，请从主平台重新打开低代码工作台');
    };

    window.addEventListener(amisSessionExpiredEvent, handleSessionExpired);
    return () => window.removeEventListener(amisSessionExpiredEvent, handleSessionExpired);
  }, []);

  useEffect(() => {
    async function bootstrap() {
      if (!projectId) {
        setLoading(false);
        setError('缺少 projectId，无法加载实时预览。');
        return;
      }

      setLoading(true);
      setError('');

      try {
        const [currentSession, projectPage] = await Promise.all([
          getSession(),
          getProjectPage(projectId)
        ]);
        setSession(currentSession);
        setPage(projectPage);
        setSchema(JSON.parse(projectPage.schema_json));
      } catch (reason) {
        setError(reason instanceof Error ? reason.message : '加载实时预览失败');
      } finally {
        setLoading(false);
      }
    }

    bootstrap();
  }, [amisToken, projectId]);

  useEffect(() => {
    if (!amisToken) {
      return;
    }

    const sanitizedSearchParams = new URLSearchParams(location.search);
    sanitizedSearchParams.delete('amisToken');
    history.replace(`${location.pathname}?${sanitizedSearchParams.toString()}`);
  }, [amisToken, history, location.pathname, location.search]);

  if (loading) {
    return (
      <div className="smart-home-shell smart-home-shell--center">
        <div className="smart-home-empty-card">正在加载实时预览...</div>
      </div>
    );
  }

  if (error || !page || !schema || !session) {
    return (
      <div className="smart-home-shell smart-home-shell--center">
        <div className="smart-home-empty-card">{error || '当前页面不可用'}</div>
      </div>
    );
  }

  if (!connectivity.reachable) {
    return (
      <div className="smart-home-shell smart-home-shell--center">
        <div className="smart-home-empty-card smart-home-empty-card--status">
          <strong>平台服务暂不可达</strong>
          <span>实时预览数据已隐藏，服务恢复后会重新显示。</span>
          <button
            type="button"
            disabled={connectivity.checking}
            onClick={() => void connectivity.probe()}
          >
            {connectivity.checking ? '正在重试...' : '重新连接'}
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className={`smart-home-shell${embed ? ' smart-home-shell--embedded' : ''}`}>
      {!embed ? (
        <div className="smart-home-preview-toolbar">
          <div className="smart-home-preview-toolbar__title">
            <strong>{page.project.name}</strong>
            <span>{session.workspace.workspaceName}</span>
            <span>{page.component_count} 个组件</span>
          </div>
          <div className="smart-home-preview-toolbar__actions">
            <button type="button" onClick={() => history.push(`/editor?projectId=${projectId}`)}>
              返回编辑
            </button>
            <button
              type="button"
              onClick={() => {
                window.location.reload();
              }}
            >
              刷新预览
            </button>
            <button
              type="button"
              onClick={() => toast.info('当前预览与项目最新保存页面保持一致')}
            >
              预览说明
            </button>
          </div>
        </div>
      ) : null}
      <div className={`smart-home-preview-stage${embed ? ' smart-home-preview-stage--embedded' : ''}`}>
        {amisRender(schema, {data: {project: page.project}}, amisEnv)}
      </div>
    </div>
  );
}
