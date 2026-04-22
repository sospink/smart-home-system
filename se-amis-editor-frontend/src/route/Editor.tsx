import React, {useEffect, useMemo, useState} from 'react';
import {Editor, ShortcutKey} from 'amis-editor';
import {toast} from 'amis';
import {RouteComponentProps} from 'react-router-dom';

import {
  AmisProjectPageResult,
  AmisSessionResult,
  getProjectPage,
  getSession,
  saveProjectPage
} from '../api';
import '../editor/DisabledEditorPlugin';
import '../custom/smart-home';

interface EditorProps extends RouteComponentProps {
  amisEnv: any;
}

function resolveSchemaUrl() {
  let host = `${window.location.protocol}//${window.location.host}`;
  if (/^\/amis-editor/.test(window.location.pathname)) {
    host += '/amis-editor';
  }
  return `${host}/schema.json`;
}

export default function EditorPage({history, location, amisEnv}: EditorProps) {
  const searchParams = useMemo(() => new URLSearchParams(location.search), [location.search]);
  const projectId = Number(searchParams.get('projectId') || '0');
  const embed = searchParams.get('embed') === '1';
  const [session, setSession] = useState<AmisSessionResult | null>(null);
  const [page, setPage] = useState<AmisProjectPageResult | null>(null);
  const [schema, setSchema] = useState<any>(null);
  const [preview, setPreview] = useState(false);
  const [isMobile, setIsMobile] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    async function bootstrap() {
      if (!projectId) {
        setLoading(false);
        setError('缺少 projectId，无法加载 Amis 编辑器。');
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
        setError(reason instanceof Error ? reason.message : '加载 Amis 编辑器失败');
      } finally {
        setLoading(false);
      }
    }

    bootstrap();
  }, [projectId]);

  async function handleSave() {
    if (!schema || !projectId) {
      return;
    }

    try {
      setSaving(true);
      const result = await saveProjectPage(projectId, JSON.stringify(schema));
      setPage(result);
      toast.success('保存成功', '提示');
      window.parent?.postMessage({type: 'amis-page-saved', projectId}, '*');
    } catch (reason) {
      toast.error(reason instanceof Error ? reason.message : '保存失败', '系统错误');
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return (
      <div className="smart-home-shell smart-home-shell--center">
        <div className="smart-home-empty-card">正在加载 Amis 编辑器...</div>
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

  return (
    <div className={`Editor-Demo${embed ? ' Editor-Demo--embedded' : ''}`}>
      {embed ? (
        <div className="smart-home-embed-bar">
          <div className="smart-home-embed-bar__title">
            <strong>{page.project.name}</strong>
            <span>{page.component_count} 个组件</span>
            <span>{page.last_saved_at}</span>
          </div>
          <div className="smart-home-embed-bar__actions">
            <button type="button" onClick={() => setIsMobile(false)}>
              PC
            </button>
            <button type="button" onClick={() => setIsMobile(true)}>
              H5
            </button>
            <button type="button" onClick={() => void handleSave()}>
              {saving ? '保存中...' : '保存'}
            </button>
          </div>
        </div>
      ) : (
        <div className="Editor-header">
          <div className="Editor-title">
            {page.project.name} / Amis 低代码编辑器
          </div>

          <div className="Editor-view-mode-group-container">
            <div className="Editor-view-mode-group">
              <div
                className={`Editor-view-mode-btn editor-header-icon ${!isMobile ? 'is-active' : ''}`}
                onClick={() => setIsMobile(false)}
              >
                PC
              </div>
              <div
                className={`Editor-view-mode-btn editor-header-icon ${isMobile ? 'is-active' : ''}`}
                onClick={() => setIsMobile(true)}
              >
                H5
              </div>
            </div>
          </div>

          <div className="Editor-header-actions">
            <div className="smart-home-header-meta">
              <span>{session.workspace.workspaceName}</span>
              <span>{page.component_count} 个组件</span>
              <span>{page.last_saved_at}</span>
            </div>
            <ShortcutKey />
            <div
              className={`header-action-btn ${preview ? 'preview-btn' : ''}`}
              onClick={() => setPreview(!preview)}
            >
              {preview ? '返回编辑' : '画布预览'}
            </div>
            <div
              className="header-action-btn"
              onClick={() => window.open(`#/preview?projectId=${projectId}`, '_blank')}
            >
              新标签预览
            </div>
            <div
              className={`header-action-btn ${saving ? 'disabled' : ''}`}
              onClick={() => void handleSave()}
            >
              {saving ? '保存中...' : '保存页面'}
            </div>
            <div className="header-action-btn exit-btn" onClick={() => history.goBack()}>
              返回主平台
            </div>
          </div>
        </div>
      )}

      <div className={`Editor-inner${embed ? ' Editor-inner--embedded' : ''}`}>
        <Editor
          theme={'cxd'}
          preview={preview}
          isMobile={isMobile}
          value={schema}
          onChange={(value: any) => setSchema(value)}
          onSave={() => void handleSave()}
          onPreview={() => setPreview(true)}
          className="is-fixed"
          $schemaUrl={resolveSchemaUrl()}
          showCustomRenderersPanel={true}
          amisEnv={amisEnv}
        />
      </div>
    </div>
  );
}
