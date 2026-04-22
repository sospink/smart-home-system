import React from 'react';
import {Renderer, RendererProps} from 'amis';
import {BasicEditor, RendererEditor} from 'amis-editor';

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

const smartHomeWidgets: SmartHomeWidgetMeta[] = [
  {
    type: 'smart-device-stat',
    name: '设备统计',
    scene: '智能家居',
    description: '展示在线设备、告警数和总体状态。',
    scaffold: {type: 'smart-device-stat', title: '在线设备', value: 128, unit: '台', trend: '+12%'}
  },
  {
    type: 'smart-environment-chart',
    name: '环境曲线',
    scene: '智能家居',
    description: '展示温湿度、空气质量等趋势数据。',
    scaffold: {
      type: 'smart-environment-chart',
      title: '环境曲线',
      values: [
        {label: '08:00', value: 21},
        {label: '10:00', value: 22},
        {label: '12:00', value: 24},
        {label: '14:00', value: 23}
      ]
    }
  },
  {
    type: 'smart-light-control',
    name: '灯光控制',
    scene: '智能照明',
    description: '展示房间灯光开关、亮度与色温状态。',
    scaffold: {type: 'smart-light-control', title: '客厅灯光', roomName: '客厅', status: '已开启', apiBinding: '/api/v1/devices/lighting/living-room'}
  },
  {
    type: 'smart-curtain-control',
    name: '窗帘控制',
    scene: '场景联动',
    description: '展示窗帘开合度与预设位控制。',
    scaffold: {type: 'smart-curtain-control', title: '阳台窗帘', roomName: '阳台', status: '75%', apiBinding: '/api/v1/devices/curtain/balcony'}
  },
  {
    type: 'smart-climate-control',
    name: '环境调节',
    scene: '环境调节',
    description: '展示空调模式、温度与风速控制状态。',
    scaffold: {type: 'smart-climate-control', title: '中央空调', roomName: '客厅', status: '制冷 24°C', apiBinding: '/api/v1/devices/climate/living-room'}
  },
  {
    type: 'smart-sensor-status',
    name: '传感器状态',
    scene: '环境监测',
    description: '展示温湿度、烟雾、人体感应等环境感知结果。',
    scaffold: {type: 'smart-sensor-status', title: '环境传感器', roomName: '主卧', status: '空气质量良好', apiBinding: '/api/v1/data/analytics'}
  },
  {
    type: 'smart-door-lock',
    name: '门锁状态',
    scene: '安防监控',
    description: '展示门锁状态、远程开锁与电量信息。',
    scaffold: {type: 'smart-door-lock', title: '入户门锁', roomName: '玄关', status: '已上锁', apiBinding: '/api/v1/devices/door-lock/entry'}
  },
  {
    type: 'smart-camera-feed',
    name: '摄像头卡片',
    scene: '安防监控',
    description: '展示摄像头在线状态、回放与快照信息。',
    scaffold: {type: 'smart-camera-feed', title: '安防摄像头', roomName: '庭院', status: '在线', apiBinding: '/api/v1/devices/cameras/front-yard'}
  },
  {
    type: 'smart-alert-list',
    name: '告警列表',
    scene: '安防中心',
    description: '展示异常事件和告警清单。',
    scaffold: {type: 'smart-alert-list', title: '告警列表', items: ['门磁异常', '烟雾预警', '设备离线']}
  },
  {
    type: 'smart-scene-action',
    name: '场景联动',
    scene: '场景联动',
    description: '展示回家、离家、影院等场景按钮。',
    scaffold: {type: 'smart-scene-action', title: '场景联动', actions: ['回家模式', '离家模式', '影院模式']}
  },
  {
    type: 'smart-device-grid',
    name: '设备网格',
    scene: '全屋控制',
    description: '展示房间内常用设备集合。',
    scaffold: {type: 'smart-device-grid', title: '设备网格', items: ['灯光', '空调', '窗帘', '音响']}
  },
  {
    type: 'smart-energy-gauge',
    name: '能源负载',
    scene: '能源中心',
    description: '展示当前能耗占比与峰值负载。',
    scaffold: {type: 'smart-energy-gauge', title: '能源负载', value: 68, unit: '%'}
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
      status: '运行稳定',
      syncText: '最近同步 1 分钟前'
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
      value: 128,
      unit: '台',
      trend: '较昨日 +12%',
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
      apiBinding: '/api/v1/data/analytics',
      desktopSpan: 7,
      values: [
        {label: '08:00', value: '21°C', width: 58},
        {label: '10:00', value: '22°C', width: 66},
        {label: '12:00', value: '24°C', width: 88},
        {label: '14:00', value: '23°C', width: 76}
      ],
      items: ['PM2.5|18|优', '湿度|46%|舒适', '负载|68%|平稳']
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
      apiBinding: '/api/v1/devices',
      desktopSpan: 5,
      items: [
        '客厅|灯光开启 · 空调制冷 24°C|正常',
        '主卧|空气质量良好 · 窗帘 75%|舒适',
        '玄关|门锁已上锁 · 门磁在线|安全',
        '庭院|摄像头在线 · 夜间巡航开启|在线'
      ]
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
      apiBinding: '/api/v1/data/query',
      desktopSpan: 6,
      items: ['高|门磁异常|玄关 · 待确认', '中|烟雾预警|厨房 · 已通知', '低|设备离线|阳台传感器 · 2 分钟']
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
      apiBinding: '/api/v1/data/visualization',
      desktopSpan: 6,
      actions: [
        '回家模式|灯光、空调、窗帘联动就绪',
        '离家模式|安防布防与节能策略已启用',
        '影院模式|客厅灯光降至 30%，窗帘闭合'
      ]
    }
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

class SmartHomeRenderer extends React.Component<SmartHomeRendererProps> {
  getSchemaProp<T = any>(key: string, fallback?: T): T {
    const props = this.props as any;
    const schema = props.$schema || {};
    const value = props[key] ?? schema[key];
    return (value ?? fallback) as T;
  }

  getTextProp(key: string, fallback: string) {
    const value = this.getSchemaProp<string | number | undefined>(key);
    if (value === undefined || value === null || String(value).trim() === '') {
      return fallback;
    }

    return String(value);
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
    return (
      <header className="smart-dashboard__hero">
        <div className="smart-dashboard__hero-main">
          <span className="smart-dashboard__eyebrow">智能家居数据概览</span>
          <h1>{this.getTextProp('title', '全屋运行概览')}</h1>
          <p>{this.getTextProp('subtitle', '设备、环境、能耗与安防状态统一监测')}</p>
        </div>
        <div className="smart-dashboard__hero-status">
          <span className="smart-dashboard__status-dot" />
          <strong>{this.getTextProp('status', '运行稳定')}</strong>
          <small>{this.getTextProp('syncText', '最近同步 1 分钟前')}</small>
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
        {this.getTextProp('apiBinding', '') ? <span className="smart-dashboard-chip">只读接口 {this.getTextProp('apiBinding', '')}</span> : null}
      </div>
    );
  }

  renderDashboardTrend() {
    const values = this.getSchemaProp<Array<{label: string; value: number | string; width?: number}>>('values', []);
    const items = this.getSchemaProp<Array<string | Record<string, any>>>('items', []);
    return (
      <article className={`smart-dashboard-panel smart-dashboard-panel--trend${this.getDashboardSpanClass(7)}`}>
        {this.renderPanelHeader()}
        <div className="smart-dashboard-trend">
          {values.map((item, index) => (
            <div className="smart-dashboard-trend__row" key={`${item.label}-${index}`}>
              <span>{item.label}</span>
              <b style={{width: `${Math.max(8, Math.min(Number(item.width ?? 58 + index * 10), 100))}%`}} />
              <em>{item.value}</em>
            </div>
          ))}
        </div>
        <div className="smart-dashboard-mini-grid">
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
        </div>
      </article>
    );
  }

  renderDashboardRooms() {
    const items = this.getSchemaProp<Array<string | Record<string, any>>>('items', []);
    return (
      <article className={`smart-dashboard-panel smart-dashboard-panel--rooms${this.getDashboardSpanClass(5)}`}>
        {this.renderPanelHeader()}
        <div className="smart-dashboard-room-list">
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
        </div>
      </article>
    );
  }

  renderDashboardAlerts() {
    const items = this.getSchemaProp<Array<string | Record<string, any>>>('items', []);
    return (
      <article className={`smart-dashboard-panel${this.getDashboardSpanClass(6)}`}>
        {this.renderPanelHeader()}
        <div className="smart-dashboard-alert-list">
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
        </div>
      </article>
    );
  }

  renderDashboardScenes() {
    const actions = this.getSchemaProp<Array<string | Record<string, any>>>('actions', []);
    return (
      <article className={`smart-dashboard-panel${this.getDashboardSpanClass(6)}`}>
        {this.renderPanelHeader()}
        <div className="smart-dashboard-scene-list">
          {actions.map(action => {
            const [title, detail] = splitTuple(action, 2);
            return (
              <div key={`${title}-${detail}`}>
                <strong>{title}</strong>
                <span>{detail}</span>
              </div>
            );
          })}
        </div>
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
      const values = this.props.values || [];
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
      return renderList(this.props.items);
    }

    if (meta.type === 'smart-scene-action') {
      return renderList(this.props.actions);
    }

    if (meta.type === 'smart-device-grid') {
      return renderList(this.props.items);
    }

    return (
      <div style={{display: 'grid', gap: 12}}>
        <div style={{display: 'flex', alignItems: 'baseline', gap: 8}}>
          <span style={{fontSize: 28, fontWeight: 700, color: '#111827'}}>
            {this.props.value ?? this.props.status ?? '--'}
          </span>
          {this.props.unit ? (
            <span style={{fontSize: 14, color: '#6b7280'}}>{this.props.unit}</span>
          ) : null}
          {this.props.trend ? (
            <span style={{fontSize: 12, color: '#16a34a'}}>{this.props.trend}</span>
          ) : null}
        </div>
        {this.props.roomName ? (
          <div style={{fontSize: 13, color: '#475467'}}>部署空间：{this.props.roomName}</div>
        ) : null}
        {this.props.apiBinding ? (
          <div style={{fontSize: 12, color: '#2563eb'}}>接口绑定：{this.props.apiBinding}</div>
        ) : null}
      </div>
    );
  }

  render() {
    const meta = getWidgetMeta(this.props.type);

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
        {this.renderBody()}
      </div>
    );
  }
}

function registerSmartHomeRenderer(widget: SmartHomeWidgetMeta) {
  @Renderer({
    test: new RegExp(`\\b${widget.type}\\b`),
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
              {name: 'apiBinding', label: '接口绑定', type: 'text'}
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
    tipName = '智能家居组件';
    settingsSchema = createSettingsSchema(widget);
  }

  return SmartHomeEditor;
}

smartHomeWidgets.forEach(registerSmartHomeRenderer);
smartHomeWidgets.forEach(registerSmartHomeEditor);
