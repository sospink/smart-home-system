import React from 'react';
import {Renderer, RendererProps, resolveVariableAndFilter} from 'amis';
import {BasicEditor, RendererEditor} from 'amis-editor';

import {request} from '../api';

interface SmartHomeRendererProps extends RendererProps {
  type: string;
  title?: string;
  subtitle?: string;
  label?: string;
  roomName?: string;
  status?: string;
  syncText?: string;
  apiBinding?: string;
  unit?: string;
  value?: string | number;
  trend?: string;
  desktopSpan?: number | string;
  level?: 'normal' | 'success' | 'warning' | 'danger' | 'muted';
  items?: Array<string | Record<string, any>>;
  actions?: Array<string | Record<string, any>>;
  values?: Array<{label: string; value: number | string; width?: number}>;
}

interface SmartHomeWidgetMeta {
  type: string;
  name: string;
  scene: string;
  description: string;
  scaffold: Record<string, any>;
}

interface SmartHomeRuntimeSnapshot {
  status?: string;
  snapshot_fresh?: boolean;
  online_metric_label?: string;
  online_metric_level?: string;
  alert_metric_label?: string;
  alert_metric_level?: string;
  snapshot_exception_count?: number;
  snapshot_exception_trend?: string;
  online_controllable_count?: number;
  real_entity_trend?: string;
  real_power_value?: number;
  real_power_unit?: string;
  real_power_trend?: string;
  trend_values?: Array<{label: string; value: number | string; width?: number}>;
  trend_items?: string[];
  room_items?: string[];
  alert_items?: string[];
  scene_actions?: string[];
}

interface SmartHomeRendererState {
  runtime: SmartHomeRuntimeSnapshot | null;
  runtimeError: string;
  runtimeLoading: boolean;
}

interface RuntimeSubscriptionState {
  runtime: SmartHomeRuntimeSnapshot | null;
  error: string;
  loading: boolean;
}

const runtimeBindingURL = '/api/amis/runtime/dashboard';
const runtimeSubscribers = new Set<(state: RuntimeSubscriptionState) => void>();
let runtimeSnapshot: SmartHomeRuntimeSnapshot | null = null;
let runtimeError = '';
let runtimeLoading = false;
let runtimeRequest: Promise<void> | null = null;
let runtimeInitialRefreshTimer: number | null = null;
let runtimeRefreshTimer: number | null = null;

function publishRuntimeState() {
  const state = {
    runtime: runtimeSnapshot,
    error: runtimeError,
    loading: runtimeLoading
  };
  runtimeSubscribers.forEach(listener => listener(state));
}

async function refreshRuntimeSnapshot() {
  if (runtimeRequest) {
    return runtimeRequest;
  }

  runtimeLoading = runtimeSnapshot === null;
  runtimeError = '';
  publishRuntimeState();
  runtimeRequest = request<{runtime: SmartHomeRuntimeSnapshot}>(
    '/runtime/dashboard',
    {method: 'get'}
  )
    .then(result => {
      runtimeSnapshot = result.runtime || null;
      runtimeError = '';
    })
    .catch(reason => {
      runtimeError =
        reason instanceof Error
          ? reason.message
          : '真实运行数据加载失败，请检查平台服务后重试';
    })
    .finally(() => {
      runtimeLoading = false;
      runtimeRequest = null;
      publishRuntimeState();
    });

  return runtimeRequest;
}

function scheduleInitialRuntimeRefresh() {
  if (
    runtimeSnapshot !== null ||
    runtimeRequest !== null ||
    runtimeInitialRefreshTimer !== null
  ) {
    return;
  }

  // 默认画布的父级 Service 会先加载运行数据，短暂延迟只用于独立组件的兜底读取。
  runtimeInitialRefreshTimer = window.setTimeout(() => {
    runtimeInitialRefreshTimer = null;
    if (runtimeSubscribers.size > 0) {
      void refreshRuntimeSnapshot();
    }
  }, 100);
}

function subscribeRuntimeSnapshot(
  listener: (state: RuntimeSubscriptionState) => void
) {
  runtimeSubscribers.add(listener);
  listener({
    runtime: runtimeSnapshot,
    error: runtimeError,
    loading: runtimeLoading
  });
  scheduleInitialRuntimeRefresh();

  if (runtimeRefreshTimer === null) {
    runtimeRefreshTimer = window.setInterval(() => {
      void refreshRuntimeSnapshot();
    }, 10000);
  }

  return () => {
    runtimeSubscribers.delete(listener);
    if (runtimeSubscribers.size === 0 && runtimeRefreshTimer !== null) {
      window.clearInterval(runtimeRefreshTimer);
      runtimeRefreshTimer = null;
    }
    if (
      runtimeSubscribers.size === 0 &&
      runtimeInitialRefreshTimer !== null
    ) {
      window.clearTimeout(runtimeInitialRefreshTimer);
      runtimeInitialRefreshTimer = null;
    }
  };
}

const smartHomeWidgets: SmartHomeWidgetMeta[] = [
  {
    type: 'smart-device-stat',
    name: '设备统计',
    scene: '智能家居',
    description: '展示在线设备、告警数和总体状态。',
    scaffold: {type: 'smart-device-stat', title: '在线设备', value: 0, unit: '台', trend: '待绑定数据源'}
  },
  {
    type: 'smart-environment-chart',
    name: '环境曲线',
    scene: '智能家居',
    description: '展示温湿度、空气质量等趋势数据。',
    scaffold: {
      type: 'smart-environment-chart',
      title: '环境曲线',
      values: []
    }
  },
  {
    type: 'smart-light-control',
    name: '灯光控制',
    scene: '智能照明',
    description: '展示房间灯光开关、亮度与色温状态。',
    scaffold: {type: 'smart-light-control', title: '灯光控制', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-curtain-control',
    name: '窗帘控制',
    scene: '场景联动',
    description: '展示窗帘开合度与预设位控制。',
    scaffold: {type: 'smart-curtain-control', title: '窗帘控制', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-climate-control',
    name: '环境调节',
    scene: '环境调节',
    description: '展示空调模式、温度与风速控制状态。',
    scaffold: {type: 'smart-climate-control', title: '环境调节', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-sensor-status',
    name: '传感器状态',
    scene: '环境监测',
    description: '展示温湿度、烟雾、人体感应等环境感知结果。',
    scaffold: {type: 'smart-sensor-status', title: '传感器状态', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-door-lock',
    name: '门锁状态',
    scene: '安防监控',
    description: '展示门锁状态、远程开锁与电量信息。',
    scaffold: {type: 'smart-door-lock', title: '门锁状态', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-camera-feed',
    name: '摄像头卡片',
    scene: '安防监控',
    description: '展示摄像头在线状态、回放与快照信息。',
    scaffold: {type: 'smart-camera-feed', title: '摄像头卡片', roomName: '未配置', status: '待绑定'}
  },
  {
    type: 'smart-alert-list',
    name: '告警列表',
    scene: '安防中心',
    description: '展示异常事件和告警清单。',
    scaffold: {type: 'smart-alert-list', title: '告警列表', items: []}
  },
  {
    type: 'smart-scene-action',
    name: '场景联动',
    scene: '场景联动',
    description: '展示回家、离家、影院等场景按钮。',
    scaffold: {type: 'smart-scene-action', title: '场景联动', actions: []}
  },
  {
    type: 'smart-device-grid',
    name: '设备网格',
    scene: '全屋控制',
    description: '展示房间内常用设备集合。',
    scaffold: {type: 'smart-device-grid', title: '设备网格', items: []}
  },
  {
    type: 'smart-energy-gauge',
    name: '能源负载',
    scene: '能源中心',
    description: '展示当前能耗占比与峰值负载。',
    scaffold: {type: 'smart-energy-gauge', title: '能源负载', value: 0, unit: '%'}
  },
  {
    type: 'smart-dashboard-hero',
    name: 'Dashboard 头部',
    scene: '数据概览',
    description: '展示全屋运行概览、项目说明和运行状态。',
    scaffold: {
      type: 'smart-dashboard-hero',
      title: '全屋运行概览',
      subtitle: '设备、环境、能耗与安防状态统一监测',
      status: '待绑定',
      syncText: '等待运行数据'
    }
  },
  {
    type: 'smart-dashboard-metric-card',
    name: 'Dashboard 指标卡',
    scene: '数据概览',
    description: '展示在线设备、舒适度、能耗、告警等核心指标。',
    scaffold: {
      type: 'smart-dashboard-metric-card',
      label: '在线设备',
      value: 0,
      unit: '台',
      trend: '待绑定数据源',
      desktopSpan: 3,
      level: 'success'
    }
  },
  {
    type: 'smart-dashboard-trend-panel',
    name: 'Dashboard 趋势面板',
    scene: '环境监测',
    description: '展示温度、湿度、能耗等只读趋势数据。',
    scaffold: {
      type: 'smart-dashboard-trend-panel',
      title: '室内环境与能耗走势',
      subtitle: '环境趋势',
      desktopSpan: 7,
      values: [],
      items: []
    }
  },
  {
    type: 'smart-dashboard-room-panel',
    name: 'Dashboard 房间状态',
    scene: '全屋状态',
    description: '展示重点空间的设备、环境与安防摘要。',
    scaffold: {
      type: 'smart-dashboard-room-panel',
      title: '重点空间运行状态',
      subtitle: '房间状态',
      desktopSpan: 5,
      items: []
    }
  },
  {
    type: 'smart-dashboard-alert-panel',
    name: 'Dashboard 安防告警',
    scene: '安防监控',
    description: '展示门磁、烟雾、离线等告警事件。',
    scaffold: {
      type: 'smart-dashboard-alert-panel',
      title: '事件与风险',
      subtitle: '安防告警',
      desktopSpan: 6,
      items: []
    }
  },
  {
    type: 'smart-dashboard-scene-panel',
    name: 'Dashboard 场景联动',
    scene: '场景联动',
    description: '展示自动化场景状态，不开放匿名控制。',
    scaffold: {
      type: 'smart-dashboard-scene-panel',
      title: '自动化概览',
      subtitle: '场景联动',
      desktopSpan: 6,
      actions: []
    }
  }
];

const smartHomeDataSourceOptions = [
  {
    label: '真实运行数据（当前工作空间）',
    value: runtimeBindingURL
  }
];

function getWidgetMeta(type: string) {
  return (
    smartHomeWidgets.find(item => item.type === type) || smartHomeWidgets[0]
  );
}

function normalizeTextItem(item: string | Record<string, any>) {
  if (typeof item === 'string') {
    return item;
  }

  return String(item.label || item.title || item.name || item.value || '');
}

function splitTuple(item: string | Record<string, any>, fallbackSize: number) {
  const normalized = normalizeTextItem(item);
  const parts = normalized.split('|').map(part => part.trim());
  while (parts.length < fallbackSize) {
    parts.push('');
  }
  return parts;
}

function renderList(items?: Array<string | Record<string, any>>) {
  if (!items || items.length === 0) {
    return <span style={{color: '#98a2b3'}}>暂无数据</span>;
  }

  return (
    <div style={{display: 'flex', flexWrap: 'wrap', gap: 8}}>
      {items.map(item => (
        <span
          key={normalizeTextItem(item)}
          style={{
            padding: '4px 10px',
            borderRadius: 999,
            background: '#eef4ff',
            color: '#1d4ed8',
            fontSize: 12
          }}
        >
          {normalizeTextItem(item)}
        </span>
      ))}
    </div>
  );
}

function renderDashboardEmpty(message: string) {
  return <div className="smart-dashboard-empty">{message}</div>;
}

class SmartHomeRenderer extends React.Component<
  SmartHomeRendererProps,
  SmartHomeRendererState
> {
  state: SmartHomeRendererState = {
    runtime: null,
    runtimeError: '',
    runtimeLoading: false
  };

  private unsubscribeRuntime: (() => void) | null = null;

  componentDidMount() {
    this.syncRuntimeSubscription();
  }

  componentDidUpdate(previousProps: SmartHomeRendererProps) {
    const previousBinding = this.getRawSchemaProp(previousProps, 'apiBinding');
    const currentBinding = this.getRawSchemaProp(this.props, 'apiBinding');
    const previousParentRuntime = Boolean((previousProps.data as any)?.runtime);
    const currentParentRuntime = Boolean((this.props.data as any)?.runtime);
    if (
      previousBinding !== currentBinding ||
      previousParentRuntime !== currentParentRuntime
    ) {
      this.syncRuntimeSubscription();
    }
  }

  componentWillUnmount() {
    this.unsubscribeRuntime?.();
  }

  getRawSchemaProp(props: SmartHomeRendererProps, key: string) {
    const schema = (props as any).$schema || {};
    return (props as any)[key] ?? schema[key];
  }

  getRuntimeBinding() {
    return String(this.getRawSchemaProp(this.props, 'apiBinding') || '').trim();
  }

  usesParentRuntimeBinding() {
    return [
      'status',
      'syncText',
      'value',
      'unit',
      'trend',
      'values',
      'items',
      'actions'
    ].some(key => {
      const value = this.getRawSchemaProp(this.props, key);
      return typeof value === 'string' && value.includes('${runtime.');
    });
  }

  getBoundRuntime() {
    const parentRuntime = (this.props.data as any)?.runtime;
    if (parentRuntime && typeof parentRuntime === 'object') {
      return parentRuntime as SmartHomeRuntimeSnapshot;
    }
    return this.state.runtime;
  }

  syncRuntimeSubscription() {
    this.unsubscribeRuntime?.();
    this.unsubscribeRuntime = null;

    if (
      this.getRuntimeBinding() !== runtimeBindingURL ||
      (this.props.data as any)?.runtime ||
      this.usesParentRuntimeBinding()
    ) {
      return;
    }

    this.unsubscribeRuntime = subscribeRuntimeSnapshot(nextState => {
      this.setState({
        runtime: nextState.runtime,
        runtimeError: nextState.error,
        runtimeLoading: nextState.loading
      });
    });
  }

  getBoundSchemaProp(key: string) {
    if (this.getRuntimeBinding() !== runtimeBindingURL) {
      return undefined;
    }

    const runtime = this.getBoundRuntime();
    if (!runtime) {
      return undefined;
    }

    switch (this.props.type) {
      case 'smart-device-stat':
      case 'smart-dashboard-metric-card':
        return {
          value: runtime.online_controllable_count,
          unit: '台',
          trend: runtime.real_entity_trend,
          status: runtime.status
        }[key];
      case 'smart-environment-chart':
      case 'smart-dashboard-trend-panel':
        return {
          values: runtime.trend_values,
          items: runtime.trend_items
        }[key];
      case 'smart-alert-list':
      case 'smart-dashboard-alert-panel':
        return key === 'items' ? runtime.alert_items : undefined;
      case 'smart-scene-action':
      case 'smart-dashboard-scene-panel':
        return key === 'actions' ? runtime.scene_actions : undefined;
      case 'smart-device-grid':
      case 'smart-dashboard-room-panel':
        return key === 'items' ? runtime.room_items : undefined;
      case 'smart-energy-gauge':
        return {
          value: runtime.real_power_value,
          unit: runtime.real_power_unit,
          trend: runtime.real_power_trend
        }[key];
      case 'smart-dashboard-hero':
        return key === 'status' ? runtime.status : undefined;
      default:
        return {
          status: runtime.status,
          trend: runtime.real_entity_trend,
          roomName: 'Home Assistant'
        }[key];
    }
  }

  getSchemaProp<T = any>(key: string, fallback?: T): T {
    const props = this.props as any;
    const schema = props.$schema || {};
    const boundValue = this.getBoundSchemaProp(key);
    const value = boundValue ?? props[key] ?? schema[key];
    if (typeof value === 'string' && value.includes('${')) {
      const resolved = resolveVariableAndFilter(value, props.data || {}, '| raw');
      return (resolved ?? fallback) as T;
    }

    return (value ?? fallback) as T;
  }

  getTextProp(key: string, fallback: string) {
    const value = this.getSchemaProp<string | number | undefined>(key);
    if (value === undefined || value === null || String(value).trim() === '') {
      return fallback;
    }

    return String(value);
  }

  getArrayProp<T>(key: string): T[] {
    const value = this.getSchemaProp<unknown>(key, []);
    return Array.isArray(value) ? (value as T[]) : [];
  }

  getDashboardSpan(defaultSpan: number) {
    const value = Number(this.getSchemaProp('desktopSpan', defaultSpan));
    const allowedSpans = [3, 4, 5, 6, 7, 8, 9, 12];
    return allowedSpans.includes(value) ? value : defaultSpan;
  }

  getDashboardSpanClass(defaultSpan: number) {
    return ` smart-dashboard-span-${this.getDashboardSpan(defaultSpan)}`;
  }

  renderDashboardHero() {
    const runtime = this.getBoundRuntime();
    const freshnessClass = runtime && runtime.snapshot_fresh === false
      ? ' smart-dashboard__hero-status--historical'
      : '';
    return (
      <header className="smart-dashboard__hero">
        <div className="smart-dashboard__hero-main">
          <span className="smart-dashboard__eyebrow">智能家居数据概览</span>
          <h1>{this.getTextProp('title', '全屋运行概览')}</h1>
          <p>{this.getTextProp('subtitle', '设备、环境、能耗与安防状态统一监测')}</p>
        </div>
        <div className={`smart-dashboard__hero-status${freshnessClass}`}>
          <span className="smart-dashboard__status-dot" />
          <strong>{this.getTextProp('status', '等待状态快照')}</strong>
          <small>{this.getTextProp('syncText', '等待最近同步数据')}</small>
        </div>
      </header>
    );
  }

  renderDashboardMetric() {
    const level = this.getTextProp('level', 'normal');
    const trend = this.getTextProp('trend', this.getTextProp('status', ''));
    const unit = this.getTextProp('unit', '');
    const levelClass =
      level === 'warning' || level === 'danger'
        ? ' smart-dashboard-warning'
        : level === 'success'
          ? ' smart-dashboard-positive'
          : level === 'muted'
            ? ' smart-dashboard-muted'
            : '';

    return (
      <article className={`smart-dashboard-card smart-dashboard-card--metric${this.getDashboardSpanClass(3)}`}>
        <span className="smart-dashboard-card__label">{this.getTextProp('label', this.getTextProp('title', '核心指标'))}</span>
        <div className="smart-dashboard-card__value">
          {this.getSchemaProp('value', '--')}
          {unit ? <span>{unit}</span> : null}
        </div>
        {trend ? (
          <p className={`smart-dashboard-card__desc${levelClass}`}>{trend}</p>
        ) : null}
      </article>
    );
  }

  renderPanelHeader() {
    return (
      <div className="smart-dashboard-panel__header">
        <div>
          <span className="smart-dashboard__eyebrow">{this.getTextProp('subtitle', '数据概览')}</span>
          <h2>{this.getTextProp('title', '运行状态')}</h2>
        </div>
      </div>
    );
  }

  renderDashboardTrend() {
    const values = this.getArrayProp<{label: string; value: number | string; width?: number}>('values');
    const items = this.getArrayProp<string | Record<string, any>>('items');
    return (
      <article className={`smart-dashboard-panel smart-dashboard-panel--trend${this.getDashboardSpanClass(7)}`}>
        {this.renderPanelHeader()}
        {values.length > 0 ? <div className="smart-dashboard-trend">
          {values.map((item, index) => (
            <div className="smart-dashboard-trend__row" key={`${item.label}-${index}`}>
              <span>{item.label}</span>
              <b style={{width: `${Math.max(8, Math.min(Number(item.width ?? 58 + index * 10), 100))}%`}} />
              <em>{item.value}</em>
            </div>
          ))}
        </div> : renderDashboardEmpty('暂无真实遥测趋势')}
        {items.length > 0 ? <div className="smart-dashboard-mini-grid">
          {items.map(item => {
            const [label, value, status] = splitTuple(item, 3);
            return (
              <div key={`${label}-${value}`}>
                <span>{label}</span>
                <strong>{value}</strong>
                <small>{status}</small>
              </div>
            );
          })}
        </div> : null}
      </article>
    );
  }

  renderDashboardRooms() {
    const items = this.getArrayProp<string | Record<string, any>>('items');
    return (
      <article className={`smart-dashboard-panel smart-dashboard-panel--rooms${this.getDashboardSpanClass(5)}`}>
        {this.renderPanelHeader()}
        {items.length > 0 ? <div className="smart-dashboard-room-list">
          {items.map(item => {
            const [room, summary, status] = splitTuple(item, 3);
            return (
              <div className="smart-dashboard-room" key={`${room}-${summary}`}>
                <strong>{room}</strong>
                <span>{summary}</span>
                <em>{status}</em>
              </div>
            );
          })}
        </div> : renderDashboardEmpty('暂无真实接入空间')}
      </article>
    );
  }

  renderDashboardAlerts() {
    const items = this.getArrayProp<string | Record<string, any>>('items');
    const runtime = this.getBoundRuntime();
    const emptyMessage = runtime && runtime.snapshot_fresh === false
      ? '历史快照未记录异常，当前告警未知'
      : '当前无真实接入异常';
    return (
      <article className={`smart-dashboard-panel${this.getDashboardSpanClass(6)}`}>
        {this.renderPanelHeader()}
        {items.length > 0 ? <div className="smart-dashboard-alert-list">
          {items.map(item => {
            const [level, title, detail] = splitTuple(item, 3);
            const dotClass = level === '高' ? ' smart-dashboard-alert-dot--high' : level === '低' ? ' smart-dashboard-alert-dot--muted' : '';
            return (
              <div key={`${title}-${detail}`}>
                <span className={`smart-dashboard-alert-dot${dotClass}`} />
                <strong>{title}</strong>
                <em>{detail}</em>
              </div>
            );
          })}
        </div> : renderDashboardEmpty(emptyMessage)}
      </article>
    );
  }

  renderDashboardScenes() {
    const actions = this.getArrayProp<string | Record<string, any>>('actions');
    return (
      <article className={`smart-dashboard-panel${this.getDashboardSpanClass(6)}`}>
        {this.renderPanelHeader()}
        {actions.length > 0 ? <div className="smart-dashboard-scene-list">
          {actions.map(action => {
            const [title, detail] = splitTuple(action, 2);
            return (
              <div key={`${title}-${detail}`}>
                <strong>{title}</strong>
                <span>{detail}</span>
              </div>
            );
          })}
        </div> : renderDashboardEmpty('暂无场景执行记录')}
      </article>
    );
  }

  renderBody() {
    const meta = getWidgetMeta(this.props.type);

    if (meta.type === 'smart-dashboard-hero') {
      return this.renderDashboardHero();
    }

    if (meta.type === 'smart-dashboard-metric-card') {
      return this.renderDashboardMetric();
    }

    if (meta.type === 'smart-dashboard-trend-panel') {
      return this.renderDashboardTrend();
    }

    if (meta.type === 'smart-dashboard-room-panel') {
      return this.renderDashboardRooms();
    }

    if (meta.type === 'smart-dashboard-alert-panel') {
      return this.renderDashboardAlerts();
    }

    if (meta.type === 'smart-dashboard-scene-panel') {
      return this.renderDashboardScenes();
    }

    if (meta.type === 'smart-environment-chart') {
      const values = this.getArrayProp<{
        label: string;
        value: number | string;
        width?: number;
      }>('values');
      if (values.length === 0) {
        return <span style={{color: '#98a2b3'}}>暂无数据</span>;
      }
      return (
        <div style={{display: 'grid', gap: 8}}>
          {values.map(item => {
            const numericValue = Number(item.value);
            const width = Number.isFinite(numericValue) ? Math.min(numericValue * 4, 100) : 48;

            return (
              <div key={item.label} style={{display: 'grid', gap: 4}}>
                <div style={{display: 'flex', justifyContent: 'space-between', fontSize: 12, color: '#475467'}}>
                  <span>{item.label}</span>
                  <span>{item.value}</span>
                </div>
                <div style={{height: 8, background: '#e5e7eb', borderRadius: 999}}>
                  <div
                    style={{
                      width: `${width}%`,
                      height: '100%',
                      borderRadius: 999,
                      background: 'linear-gradient(90deg, #60a5fa 0%, #2563eb 100%)'
                    }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      );
    }

    if (meta.type === 'smart-alert-list') {
      return renderList(this.getArrayProp('items'));
    }

    if (meta.type === 'smart-scene-action') {
      return renderList(this.getArrayProp('actions'));
    }

    if (meta.type === 'smart-device-grid') {
      return renderList(this.getArrayProp('items'));
    }

    const value = this.getSchemaProp<string | number>(
      'value',
      this.getSchemaProp<string | number>('status', '--')
    );
    const unit = this.getTextProp('unit', '');
    const trend = this.getTextProp('trend', '');
    const roomName = this.getTextProp('roomName', '');

    return (
      <div style={{display: 'grid', gap: 12}}>
        <div style={{display: 'flex', alignItems: 'baseline', gap: 8}}>
          <span style={{fontSize: 28, fontWeight: 700, color: '#111827'}}>
            {value}
          </span>
          {unit ? (
            <span style={{fontSize: 14, color: '#6b7280'}}>{unit}</span>
          ) : null}
          {trend ? (
            <span style={{fontSize: 12, color: '#16a34a'}}>{trend}</span>
          ) : null}
        </div>
        {roomName ? (
          <div style={{fontSize: 13, color: '#475467'}}>部署空间：{roomName}</div>
        ) : null}
      </div>
    );
  }

  render() {
    const meta = getWidgetMeta(this.props.type);
    const showRuntimeFeedback =
      this.getRuntimeBinding() === runtimeBindingURL &&
      !(this.props.data as any)?.runtime;

    if (meta.type.startsWith('smart-dashboard-')) {
      return this.renderBody();
    }

    return (
      <div
        style={{
          border: '1px solid #dbe5f2',
          borderRadius: 8,
          background: '#ffffff',
          padding: 16,
          boxShadow: '0 8px 24px rgba(15, 23, 42, 0.06)'
        }}
      >
        <div style={{display: 'grid', gap: 6, marginBottom: 14}}>
          <div style={{display: 'flex', justifyContent: 'space-between', gap: 12}}>
            <strong style={{fontSize: 16, color: '#111827'}}>
              {this.props.title || meta.name}
            </strong>
            <span style={{fontSize: 12, color: '#2563eb'}}>{meta.scene}</span>
          </div>
          <span style={{fontSize: 12, color: '#6b7280'}}>{meta.description}</span>
        </div>
        {showRuntimeFeedback && this.state.runtimeLoading ? (
          <div style={{marginBottom: 10, color: '#667085', fontSize: 12}}>
            正在加载真实运行数据...
          </div>
        ) : null}
        {showRuntimeFeedback && this.state.runtimeError ? (
          <div style={{marginBottom: 10, color: '#b42318', fontSize: 12}}>
            {this.state.runtimeError}
          </div>
        ) : null}
        {this.renderBody()}
      </div>
    );
  }
}

function registerSmartHomeRenderer(widget: SmartHomeWidgetMeta) {
  @Renderer({
    type: widget.type,
    name: widget.type
  })
  class SmartHomeTypedRenderer extends SmartHomeRenderer {}

  return SmartHomeTypedRenderer;
}

function createSettingsSchema(widget: SmartHomeWidgetMeta) {
  return {
    title: `${widget.name}配置`,
    body: [
      {
        type: 'tabs',
        tabsMode: 'line',
        className: 'm-t-n-xs',
        contentClassName: 'no-border p-l-none p-r-none',
        tabs: [
          {
            title: '常规',
            controls: [
              {name: 'title', label: '组件标题', type: 'text'},
              {name: 'subtitle', label: '副标题/分组', type: 'text'},
              {name: 'label', label: '指标名称', type: 'text'},
              {name: 'roomName', label: '部署空间', type: 'text'},
              {name: 'status', label: '状态文本', type: 'text'},
              {name: 'syncText', label: '同步说明', type: 'text'},
              {name: 'value', label: '主指标', type: 'text'},
              {name: 'unit', label: '指标单位', type: 'text'},
              {name: 'trend', label: '趋势说明', type: 'text'},
              {
                name: 'desktopSpan',
                label: '桌面宽度',
                type: 'select',
                options: [
                  {label: '25%（3/12）', value: 3},
                  {label: '33%（4/12）', value: 4},
                  {label: '42%（5/12）', value: 5},
                  {label: '50%（6/12）', value: 6},
                  {label: '58%（7/12）', value: 7},
                  {label: '67%（8/12）', value: 8},
                  {label: '75%（9/12）', value: 9},
                  {label: '整行（12/12）', value: 12}
                ],
                description: '用于固定 Dashboard 组件在桌面端占用的 12 栅格宽度；H5 自动单列展示。'
              },
              {
                name: 'level',
                label: '状态级别',
                type: 'select',
                options: [
                  {label: '普通', value: 'normal'},
                  {label: '成功', value: 'success'},
                  {label: '提醒', value: 'warning'},
                  {label: '危险', value: 'danger'},
                  {label: '弱化', value: 'muted'}
                ]
              },
              {
                name: 'apiBinding',
                label: '数据源绑定',
                type: 'select',
                searchable: true,
                clearable: true,
                options: smartHomeDataSourceOptions,
                description: '绑定后读取当前工作空间真实设备、遥测和场景数据；其它接口请使用 Amis 原生数据组件配置。'
              }
            ]
          },
          {
            title: '数组数据',
            controls: [
              {
                name: 'items',
                label: '列表项',
                type: 'combo',
                multiple: true,
                items: [{name: 'label', label: '内容', type: 'text'}]
              },
              {
                name: 'actions',
                label: '场景动作',
                type: 'combo',
                multiple: true,
                items: [{name: 'label', label: '内容', type: 'text'}]
              },
              {
                name: 'values',
                label: '趋势数据',
                type: 'combo',
                multiple: true,
                items: [
                  {name: 'label', label: '标签', type: 'text'},
                  {name: 'value', label: '数值', type: 'text'},
                  {name: 'width', label: '进度宽度', type: 'input-number', min: 0, max: 100}
                ]
              }
            ]
          }
        ]
      }
    ]
  };
}

function registerSmartHomeEditor(widget: SmartHomeWidgetMeta) {
  @RendererEditor(widget.type, {
    name: widget.name,
    description: widget.description,
    type: widget.type,
    scaffold: widget.scaffold,
    previewSchema: widget.scaffold
  })
  class SmartHomeEditor extends BasicEditor {
    tipName = widget.name;
    settingsSchema = createSettingsSchema(widget);
  }

  return SmartHomeEditor;
}

smartHomeWidgets.forEach(registerSmartHomeRenderer);
smartHomeWidgets.forEach(registerSmartHomeEditor);
