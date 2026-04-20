# 工业级全屋智能中枢控制系统 — 前端架构设计文档

> **用途**：本文档用于架构图绘制、功能模块拆解、角色鉴权设计、开源组件选型。
> **技术栈**：React 18 + TypeScript + Vite
> **阶段目标**：招标演示阶段（2~3周，1人），覆盖全部 ▲ 重点核查项

---

## 一、整体前端架构概览

```
┌─────────────────────────────────────────────────────────────────┐
│                        用户浏览器 / 大屏终端                        │
├──────────────┬──────────────────────────────┬───────────────────┤
│  管理控制台    │     低代码应用开发工作台          │   智慧家居数字大屏   │
│  Admin App   │        IDE App               │   Dashboard App   │
│  /admin/*    │        /ide/*                │   /screen/*       │
├──────────────┴──────────────────────────────┴───────────────────┤
│                       共享基础层 (Shared)                          │
│   Auth Store │ Device Store │ Theme │ i18n │ HTTP Client │ WS    │
├─────────────────────────────────────────────────────────────────┤
│                   轻量 Mock / BFF 后端 (Node.js)                   │
│   Express + Mock.js │ JWT Auth │ WebSocket Server │ REST API     │
└─────────────────────────────────────────────────────────────────┘
```

### 三大前端子应用（单仓多应用 Monorepo）

| 子应用 | 路由前缀 | 核心功能 | 覆盖合同条款 |
|--------|---------|---------|------------|
| **Admin 管理控制台** | `/admin` | 设备管理、用户权限、API文档、数据统计 | 1/8/9/10/17/20/21▲/53~57 |
| **IDE 低代码工作台** | `/ide` | 拖拽设计器、代码编辑器、组件库、模板库 | 22~31/39~42▲ |
| **Screen 数字大屏** | `/screen` | 全屏设备监控、实时图表、场景控制 | 35~38 |

---

## 二、项目目录结构

```
smart-home-platform/
├── packages/
│   ├── shared/                    # 共享工具库
│   │   ├── src/
│   │   │   ├── api/               # HTTP Client (Axios封装)
│   │   │   ├── auth/              # JWT 工具、权限守卫 Hook
│   │   │   ├── store/             # Zustand 全局状态
│   │   │   │   ├── authStore.ts   # 用户登录态、角色、Token
│   │   │   │   ├── deviceStore.ts # 设备列表、实时状态
│   │   │   │   └── appStore.ts    # 应用项目列表
│   │   │   ├── mock/              # Mock.js 数据工厂
│   │   │   ├── types/             # 全局 TypeScript 类型定义
│   │   │   └── ws/                # WebSocket 客户端封装
│   │   └── package.json
│   │
│   ├── admin/                     # 管理控制台子应用
│   │   ├── src/
│   │   │   ├── pages/
│   │   │   │   ├── Dashboard/     # 首页数据概览
│   │   │   │   ├── Devices/       # 设备管理（列表/详情/控制）
│   │   │   │   ├── ApiExplorer/   # ▲ API在线调试工具
│   │   │   │   ├── Users/         # 用户与权限管理
│   │   │   │   ├── Data/          # 数据分析与导出
│   │   │   │   └── Settings/      # 系统设置
│   │   │   ├── components/
│   │   │   └── router/            # 路由定义 + 鉴权守卫
│   │   └── package.json
│   │
│   ├── ide/                       # 低代码开发工作台子应用
│   │   ├── src/
│   │   │   ├── pages/
│   │   │   │   ├── Projects/      # 应用项目管理
│   │   │   │   ├── Editor/        # ▲ 低代码拖拽编辑器（核心）
│   │   │   │   │   ├── Canvas/    # 拖拽画布
│   │   │   │   │   ├── Panel/     # 左侧组件面板
│   │   │   │   │   ├── Props/     # 右侧属性配置
│   │   │   │   │   └── Toolbar/   # 顶部工具栏
│   │   │   │   ├── CodeEditor/    # Monaco 代码编辑器
│   │   │   │   ├── Templates/     # ▲ 应用模板库（≥8个）
│   │   │   │   └── Publish/       # 发布与分享
│   │   │   └── components/
│   │   │       └── ComponentLib/  # ▲ UI组件库（≥30种）
│   │   └── package.json
│   │
│   └── screen/                    # 数字大屏子应用
│       ├── src/
│       │   ├── pages/
│       │   │   ├── ScreenEditor/  # 大屏布局编辑器
│       │   │   └── ScreenView/    # 大屏全屏展示
│       │   └── components/
│       │       └── Charts/        # ECharts 图表组件
│       └── package.json
│
├── server/                        # 轻量 BFF / Mock 后端
│   ├── src/
│   │   ├── routes/                # REST API 路由
│   │   ├── middleware/            # JWT 验证中间件
│   │   ├── mock/                  # Mock 数据生成器
│   │   └── ws/                    # WebSocket 推送服务
│   └── package.json
│
├── package.json                   # Monorepo 根配置 (pnpm workspaces)
├── pnpm-workspace.yaml
└── vite.config.ts
```

---

## 三、技术选型详表

### 3.1 核心框架与构建

| 类别 | 选型 | 版本 | 理由 |
|------|------|------|------|
| UI框架 | React | 18.x | 生态最广，Hooks完善，招标演示阶段开发效率高 |
| 语言 | TypeScript | 5.x | 类型安全，IDE提示好，减少低级错误 |
| 构建工具 | Vite | 5.x | 极速热更新，单人开发体验最佳 |
| 包管理 | pnpm | 8.x | 支持workspace，monorepo首选 |
| 路由 | React Router | v6 | 嵌套路由 + 懒加载，与鉴权守卫配合 |
| 状态管理 | Zustand | 4.x | 轻量无样板代码，适合演示项目，比Redux简单 |
| HTTP请求 | Axios | 1.x | 拦截器统一处理Token刷新、错误提示 |

### 3.2 UI组件库

| 选型 | 用途 | 理由 |
|------|------|------|
| **Ant Design Pro + ProComponents** | Admin / IDE / Screen 的默认页面框架与业务组件 | 企业级后台范式成熟，列表/表单/详情/布局能力完整，最符合本项目管理型平台定位 |
| **Ant Design 5.x** | 基础组件、设计 Tokens、反馈组件与主题能力 | 与 ProComponents 同源，能统一全局视觉、交互与主题配置 |
| **Tailwind CSS 3.x** | 白名单例外内核区域的局部布局辅助 | 仅允许用于 `Monaco Editor`、`ECharts`、`react-grid-layout`、`Puck`、`react-flow`、拖拽画布等区域，不得主导整页视觉 |
| **shadcn/ui** | 特殊受限场景的备选方案 | 非默认选型，仅在 Ant / Pro 官方组件明显不满足需求且完成评估后才允许引入 |

> **统一约束**：Admin、IDE、Screen 三类前端页面的外层布局、标题区、筛选区、表单区、弹层区、工具栏、属性面板默认必须遵循 Ant Design Pro 规范。即使内核区域使用白名单例外组件，也不允许整页脱离 Ant Design Pro。
>
> `awesome-design-md` 仅用于视觉灵感参考，不得替代后台、工作台、数字大屏的 Ant Design Pro 规范。

### 3.3 低代码编辑器（▲ 最重要）

| 方案 | 优点 | 缺点 | 推荐度 |
|------|------|------|--------|
| **阿里 lowcode-engine** | 功能最完整、MIT协议、文档好 | 集成成本约1~2周 | ⭐⭐⭐⭐⭐ 首选 |
| **百度 amis** | 纯JSON配置驱动、组件最多 | 视觉风格固定，定制难 | ⭐⭐⭐⭐ 备选 |
| **react-grid-layout + 自研** | 完全可控 | 工作量大，2~3周 | ⭐⭐⭐ 时间不够时放弃 |

> **2~3周单人方案**：使用 `react-dnd`（拖拽） + `react-grid-layout`（网格布局）自制简化版拖拽画布，模拟低代码交互。视觉效果够用于演示截图，不需要用完整低代码引擎。

### 3.4 代码编辑器

| 选型 | 说明 |
|------|------|
| **Monaco Editor** (`@monaco-editor/react`) | VS Code同款，支持HTML/CSS/JS/TypeScript语法高亮、补全、格式化，10分钟集成 |

### 3.5 数据可视化

| 选型 | 用途 | 说明 |
|------|------|------|
| **Apache ECharts** (`echarts` + `echarts-for-react`) | 所有图表 | 折线/柱状/饼图/仪表盘/热力图，一个库全覆盖，≥10种图表类型 |
| **react-grid-layout** | 大屏拖拽布局 | 支持拖拽调整组件位置和大小，大屏编辑器必备 |

### 3.6 API文档与调试（▲ 第21条）

| 选型 | 说明 |
|------|------|
| **Swagger UI React** (`swagger-ui-react`) | 嵌入式API文档+在线调试，15分钟集成 |
| 或 **自研简版调试器** | 用Axios+Monaco Editor手写一个请求面板，视觉更可控 |

### 3.7 Mock与轻量后端

| 选型 | 用途 |
|------|------|
| **Express.js** | 轻量BFF服务器 |
| **Mock.js** | 生成逼真的随机设备数据、用户数据 |
| **jsonwebtoken** | JWT 生成与验证 |
| **ws** 或 **socket.io** | WebSocket 服务端，推送模拟设备实时数据 |
| **lowdb** 或 内存JSON | 轻量"数据库"，存储演示用的设备/用户/应用数据 |

### 3.8 其他工具

| 选型 | 用途 |
|------|------|
| **qrcode.react** | 应用分享二维码生成 |
| **react-resizable** | 拖拽调整面板尺寸 |
| **dayjs** | 时间处理（替代moment） |
| **ahooks** | React实用Hook集合（useWebSocket/useRequest等） |
| **react-i18next** | 多语言（中/英，演示用） |
| **Framer Motion** | 界面过渡动画，提升视觉质感 |

---

## 四、10大功能模块前端实现方案

### 模块1：设备接入与管理

**前端职责**：展示设备列表、设备详情、实时状态、控制面板

```
设备管理页
├── DeviceListPage          设备列表（卡片视图 + 表格视图切换）
│   ├── DeviceFilterBar     筛选：按类型/分组/在线状态
│   ├── DeviceCard          设备卡片：图标/名称/状态/快捷控制
│   └── DeviceTable         设备表格：批量操作
├── DeviceDetailPage        设备详情
│   ├── DeviceInfo          基础信息（型号/协议/IP/MAC）
│   ├── DeviceProperties    属性面板（实时属性值，WebSocket刷新）
│   ├── DeviceControl       控制面板（开关/滑块/色彩选择器等）
│   ├── DeviceHistory       历史数据折线图（ECharts）
│   └── DeviceEventLog      事件日志列表
└── DeviceModelPage         设备模型管理（属性/功能点/事件定义）
```

**关键组件**：
- `<DeviceStatusBadge>` — 在线/离线状态徽章，WebSocket实时更新
- `<DeviceControlPanel>` — 根据设备模型动态渲染控制UI（开关/滑块/颜色/枚举）
- `<RealtimeChart>` — ECharts折线图，定时向Mock后端拉取新数据点追加

**Mock数据策略**：
```typescript
// 每3秒推送一次设备状态变化（WebSocket）
// 模拟10~20台设备，覆盖：灯光/空调/窗帘/传感器/摄像头
const mockDevices = [
  { id: 'light_001', name: '客厅吊灯', type: 'light', online: true, brightness: 80, color: '#fff' },
  { id: 'ac_001', name: '主卧空调', type: 'ac', online: true, temp: 26, mode: 'cool' },
  { id: 'curtain_001', name: '阳台窗帘', type: 'curtain', online: true, position: 60 },
  { id: 'sensor_001', name: '客厅温湿度传感器', type: 'sensor', online: true, temp: 24.5, humidity: 65 },
  // ...
]
```

---

### 模块2：BaaS 服务层（前端视角）

**前端职责**：提供BaaS能力的管理界面，不实现BaaS本身

```
BaaS管理页（在Admin控制台内）
├── DatabasePage            云端数据库管理
│   ├── CollectionList      数据集合列表
│   ├── DataTable           数据表格（支持增删改查）
│   └── QueryBuilder        可视化查询构建器
├── StoragePage             对象存储管理
│   ├── FileList            文件列表（图片预览/下载/删除）
│   └── FileUploader        拖拽上传区域
├── FunctionsPage           云函数管理
│   ├── FunctionList        函数列表（名称/语言/最后执行时间）
│   ├── FunctionEditor      Monaco代码编辑器（Node.js/Python）
│   └── ExecutionLog        执行日志
└── SchedulerPage           定时任务管理
    ├── TaskList            任务列表（Cron表达式/启用状态）
    └── TaskForm            新建/编辑任务
```

---

### 模块3：API 开放平台（▲ 第21条）

**前端职责**：Swagger UI嵌入 + 自研在线调试器

```
ApiExplorerPage
├── ApiCategoryNav          左侧API分类导航
│   ├── 设备控制 API
│   ├── 场景管理 API
│   ├── 数据查询 API
│   └── 用户管理 API
├── ApiDocPanel             中间文档展示区
│   ├── EndpointCard        接口卡片（Method/Path/描述）
│   └── SwaggerEmbed        嵌入Swagger UI（完整交互文档）
└── ApiDebugPanel           右侧调试面板
    ├── RequestBuilder      请求构建（Header/Params/Body）
    ├── SendButton          发送请求（调用Mock后端真实接口）
    └── ResponseViewer      响应展示（状态码/耗时/JSON高亮）
```

**截图策略**：调用真实的 `/api/devices` 接口，返回Mock设备数据，Response展示完整JSON，截图视觉效果专业。

---

### 模块4：应用开发工作台（▲ 第22/24/25/26条）

**这是整个前端的核心，也是最费时间的模块**

```
IDE 工作台（独立子应用 /ide）
│
├── ProjectsPage            项目管理
│   ├── ProjectGrid         项目卡片网格（应用名/图标/最后修改时间）
│   ├── CreateProjectModal  新建项目（名称/类型：Web/H5）
│   └── ProjectActions      导入/导出/删除
│
└── EditorPage              编辑器主界面（三栏布局）
    ├── EditorToolbar        顶部工具栏
    │   ├── 撤销/重做
    │   ├── 切换模式（设计/代码/预览）
    │   ├── 设备预览（桌面/平板/手机）
    │   └── 保存/发布按钮
    │
    ├── ComponentPanel       左侧组件面板（▲ ≥30种组件）
    │   ├── ComponentSearch  搜索组件
    │   ├── 基础组件分组
    │   │   ├── 按钮 Button
    │   │   ├── 文本 Text
    │   │   ├── 图片 Image
    │   │   ├── 图标 Icon
    │   │   ├── 分割线 Divider
    │   │   └── 容器 Container
    │   ├── 表单组件分组
    │   │   ├── 输入框 Input
    │   │   ├── 开关 Switch
    │   │   ├── 滑块 Slider
    │   │   ├── 下拉选择 Select
    │   │   ├── 单选 Radio
    │   │   └── 复选 Checkbox
    │   ├── 展示组件分组
    │   │   ├── 表格 Table
    │   │   ├── 列表 List
    │   │   ├── 卡片 Card
    │   │   ├── 标签 Tag
    │   │   ├── 徽标 Badge
    │   │   └── 进度条 Progress
    │   ├── 图表组件分组
    │   │   ├── 折线图 LineChart
    │   │   ├── 柱状图 BarChart
    │   │   ├── 饼图 PieChart
    │   │   ├── 仪表盘 GaugeChart
    │   │   └── 面积图 AreaChart
    │   └── 智能家居专用组件分组（▲ 第27条）
    │       ├── 灯光控制面板 LightControl
    │       ├── 空调控制面板 AcControl
    │       ├── 窗帘控制 CurtainControl
    │       ├── 温湿度显示 TempHumidity
    │       ├── 能耗统计 EnergyStats
    │       ├── 场景按钮 SceneButton
    │       ├── 安防状态 SecurityPanel
    │       └── 设备状态指示灯 DeviceIndicator
    │
    ├── DesignCanvas         中间拖拽画布
    │   ├── DropZone         接受组件拖入（react-dnd）
    │   ├── GridOverlay      网格参考线（布局辅助）
    │   ├── SelectionBox     选中态高亮边框
    │   └── PreviewFrame     预览模式（iframe沙箱）
    │
    └── PropsPanel           右侧属性配置面板
        ├── ComponentTree    组件树（层级结构）
        ├── StyleEditor      样式配置（颜色/字体/间距）
        ├── PropsForm        属性表单（根据组件类型动态渲染）
        ├── EventBinder      事件绑定（点击/设备状态变化触发）
        └── ApiBinding       API绑定（选择接口 → 绑定到组件数据）
```

**30+组件清单（用于▲截图）**：

| 分类 | 组件 | 数量 |
|------|------|------|
| 基础 | Button、Text、Image、Icon、Divider、Container、Link | 7 |
| 表单 | Input、Switch、Slider、Select、Radio、Checkbox、DatePicker、ColorPicker | 8 |
| 展示 | Table、List、Card、Tag、Badge、Progress、Alert、Tooltip、Modal | 9 |
| 图表 | LineChart、BarChart、PieChart、GaugeChart、AreaChart、HeatMap | 6 |
| 智能家居 | LightControl、AcControl、CurtainControl、TempHumidity、EnergyStats、SceneButton、SecurityPanel、DeviceIndicator | 8 |
| **合计** | | **38种** ✅（超过30种要求） |

---

### 模块5：应用管理与发布

```
PublishPage
├── BuildPreview        打包预览（显示文件列表和大小）
├── DeployTarget        发布目标选择（云端URL / 本地下载）
├── QrcodeShare         二维码生成（qrcode.react）
└── VersionHistory      版本历史列表（快照记录）
```

---

### 模块6：智慧家居数字大屏

```
Screen 子应用（/screen，独立全屏）
│
├── ScreenEditorPage    大屏编辑器
│   ├── WidgetPanel     左侧图表组件面板
│   ├── GridCanvas      react-grid-layout 拖拽网格画布
│   └── WidgetConfig    右侧组件数据源配置
│
└── ScreenViewPage      大屏展示（全屏，深色科技主题）
    ├── HeaderBar       顶部：系统名称 / 时间 / 天气
    ├── DeviceOverview  设备总览：在线率/告警数/运行时长
    ├── FloorPlan       房间平面图 + 设备热点标注
    ├── RealtimeCharts  实时数据图表区（温湿度/能耗折线图）
    ├── DeviceGrid      设备状态卡片网格
    └── SceneControl    场景快捷控制（回家/离家/影院/睡眠）
```

**Mock数据刷新策略（模拟"实时"）**：
```typescript
// 定时器每1秒更新一次，模拟传感器数据波动
useEffect(() => {
  const timer = setInterval(() => {
    setTemperature(prev => prev + (Math.random() - 0.5) * 0.2)
    setHumidity(prev => Math.max(40, Math.min(80, prev + (Math.random() - 0.5))))
    setEnergyData(prev => [...prev.slice(-59), Math.random() * 5 + 2])
  }, 1000)
  return () => clearInterval(timer)
}, [])
```

---

### 模块7：开发者工具与资源（▲ 第41条）

```
DocsPage（开发者文档中心）
├── QuickStart          快速入门（Step组件引导）
├── ApiReference        API参考（Swagger UI嵌入）
├── ComponentDocs       组件文档（每个组件的Props说明）
├── CodeExamples        ▲ 代码示例库
│   ├── 智能照明控制示例
│   ├── 环境监测面板示例
│   ├── 场景联动配置示例
│   ├── 能耗统计仪表板示例
│   ├── 安防监控面板示例
│   ├── WebSocket设备推送示例
│   ├── MQTT消息订阅示例
│   ├── 定时场景触发示例
│   ├── 多设备批量控制示例
│   └── 数据导出功能示例
└── SdkDocs             SDK文档（JS / Python）
```

---

### 模块8：应用模板库（▲ 第42条，≥8个）

```
TemplatesPage
├── TemplateFilter      筛选（按场景分类）
└── TemplateGrid        模板卡片网格

8个必须的模板：
1. 🏠 全屋设备总控面板      - 所有设备的统一控制中心
2. 💡 智能照明控制           - 灯光亮度/色温/分区控制
3. 🌡️ 环境监测看板           - 温湿度/CO2/PM2.5实时监测
4. ⚡ 能源管理统计           - 用电量/用水量趋势分析
5. 🔒 安防监控面板           - 摄像头/门锁/传感器状态
6. 🎬 场景联动配置           - 回家/离家/影院等场景编辑
7. 📊 设备数据分析报表       - 历史数据统计与图表
8. 🏢 样板间展示大屏         - 客户参观专用全屏展示
```

---

### 模块9：数据服务与分析

```
DataPage
├── DataOverview        数据概览（今日数据量/设备活跃数）
├── DeviceDataQuery     设备历史数据查询
│   ├── QueryForm       筛选条件（设备/时间范围/数据类型）
│   ├── DataChart       ECharts折线图展示查询结果
│   └── DataTable       数据表格
├── StatisticsPage      统计分析（聚合/平均/最大最小）
└── ExportPage          数据导出（CSV/Excel/JSON）
    └── ExportForm      选择设备/时间范围/格式 → 下载
```

---

### 模块10：用户与权限管理

```
UsersPage
├── UserList            用户列表
│   ├── UserTable       表格（用户名/角色/状态/创建时间）
│   ├── BatchImport     批量导入（Excel/CSV上传）
│   └── UserActions     启用/停用/重置密码
├── RolesPage           角色管理
│   ├── RoleList        角色列表（管理员/开发者）
│   └── PermissionMatrix 权限矩阵配置（功能点开关）
├── TenantPage          租户/工作空间管理
└── AuditLogPage        操作审计日志
    └── LogTable        操作记录（操作类型/用户/时间/IP）
```

---

## 五、角色权限体系设计

### 5.1 角色定义

```
角色体系（RBAC）
│
├── SuperAdmin（超级管理员）
│   └── 权限：全平台所有功能，包括租户管理、系统配置
│
├── TenantAdmin（租户管理员）
│   └── 权限：本租户内所有功能（设备/用户/应用/数据）
│
└── Developer（开发者）
    └── 权限：应用开发工作台、API调用、分配的设备范围
```

### 5.2 权限矩阵

| 功能模块 | SuperAdmin | TenantAdmin | Developer |
|---------|-----------|-------------|-----------|
| 设备管理（查看） | ✅ | ✅ | ✅（限授权设备）|
| 设备管理（控制） | ✅ | ✅ | ✅（限授权设备）|
| 设备模型配置 | ✅ | ✅ | ❌ |
| BaaS数据库管理 | ✅ | ✅ | ✅（本人应用）|
| 云函数管理 | ✅ | ✅ | ✅（本人函数）|
| API调试工具 | ✅ | ✅ | ✅ |
| 低代码工作台 | ✅ | ✅ | ✅ |
| 应用发布 | ✅ | ✅ | ✅（本人应用）|
| 数字大屏查看 | ✅ | ✅ | ✅ |
| 数字大屏编辑 | ✅ | ✅ | ❌ |
| 用户管理 | ✅ | ✅（本租户）| ❌ |
| 角色权限配置 | ✅ | ✅（本租户）| ❌ |
| 审计日志 | ✅ | ✅（本租户）| ❌ |
| 租户管理 | ✅ | ❌ | ❌ |
| 系统设置 | ✅ | ❌ | ❌ |

### 5.3 前端路由鉴权设计

```typescript
// 路由守卫结构
const routes = [
  {
    path: '/login',
    element: <LoginPage />                         // 公开路由
  },
  {
    path: '/admin',
    element: <AuthGuard allowedRoles={['SuperAdmin', 'TenantAdmin', 'Developer']} />,
    children: [
      { path: 'dashboard', element: <DashboardPage /> },
      { path: 'devices',   element: <DevicesPage /> },
      { path: 'api',       element: <ApiExplorerPage /> },
      {
        path: 'users',
        // 仅 Admin 可访问
        element: <RoleGuard allowedRoles={['SuperAdmin', 'TenantAdmin']}><UsersPage /></RoleGuard>
      },
      {
        path: 'settings',
        // 仅 SuperAdmin 可访问
        element: <RoleGuard allowedRoles={['SuperAdmin']}><SettingsPage /></RoleGuard>
      },
    ]
  },
  {
    path: '/ide',
    element: <AuthGuard allowedRoles={['SuperAdmin', 'TenantAdmin', 'Developer']} />,
    children: [
      { path: 'projects', element: <ProjectsPage /> },
      { path: 'editor/:appId', element: <EditorPage /> },
      { path: 'templates', element: <TemplatesPage /> },
    ]
  },
  {
    path: '/screen',
    element: <AuthGuard allowedRoles={['SuperAdmin', 'TenantAdmin', 'Developer']} />,
    children: [
      { path: 'view/:screenId', element: <ScreenViewPage /> },
      {
        path: 'editor/:screenId',
        element: <RoleGuard allowedRoles={['SuperAdmin', 'TenantAdmin']}><ScreenEditorPage /></RoleGuard>
      },
    ]
  }
]

// AuthGuard 实现
const AuthGuard = ({ allowedRoles, children }) => {
  const { user, token } = useAuthStore()
  if (!token) return <Navigate to="/login" />
  if (!allowedRoles.includes(user.role)) return <Navigate to="/403" />
  return children
}
```

### 5.4 JWT Token 结构

```typescript
// JWT Payload
interface JWTPayload {
  sub: string          // 用户ID
  username: string     // 用户名
  role: 'SuperAdmin' | 'TenantAdmin' | 'Developer'
  tenantId: string     // 租户ID（多租户隔离）
  permissions: string[] // 细粒度权限列表（可选）
  iat: number          // 签发时间
  exp: number          // 过期时间（24小时）
}

// 前端存储：localStorage（演示阶段）
// 生产环境建议：httpOnly Cookie
```

---

## 六、轻量后端（Mock BFF）设计

### API 路由规划

```
POST   /api/auth/login              登录，返回JWT Token
POST   /api/auth/logout             登出
GET    /api/auth/me                 获取当前用户信息

GET    /api/devices                 设备列表
GET    /api/devices/:id             设备详情
PUT    /api/devices/:id/control     控制设备（发送指令）
GET    /api/devices/:id/history     设备历史数据

GET    /api/apps                    应用项目列表
POST   /api/apps                    创建应用
GET    /api/apps/:id                应用详情
PUT    /api/apps/:id                更新应用
DELETE /api/apps/:id                删除应用
POST   /api/apps/:id/publish        发布应用

GET    /api/templates               模板列表
GET    /api/templates/:id           模板详情
POST   /api/templates/:id/clone     从模板克隆应用

GET    /api/users                   用户列表（Admin）
POST   /api/users                   创建用户（Admin）
PUT    /api/users/:id               更新用户（Admin）

GET    /api/data/query              数据查询（时序数据）
GET    /api/data/stats              统计聚合
GET    /api/data/export             数据导出

WS     /ws/devices                  设备实时状态推送
```

---

## 七、2~3周单人开发排期

### Week 1：基础框架 + 管理控制台 + API调试（▲优先）

| 天 | 任务 | 产出 |
|----|------|------|
| Day1 | 搭建Monorepo项目结构，Vite+React+TypeScript+Ant Design Pro / ProComponents / ConfigProvider 配置 | 项目跑起来 |
| Day2 | 轻量后端：Express + JWT + Mock数据 + WebSocket | 后端可用 |
| Day3 | 登录页 + AuthGuard + Zustand认证Store | 鉴权体系完成 |
| Day4 | Admin控制台：导航布局 + Dashboard首页（数据概览卡片）| 骨架完成 |
| Day5 | 设备管理列表 + 设备详情 + WebSocket实时状态 | 设备模块完成 |
| Day6 | **▲ API在线调试工具**（Swagger UI嵌入 + 自研请求面板）| 截图可用 |
| Day7 | 用户管理 + 角色权限配置页面 | 权限模块完成 |

### Week 2：低代码工作台（▲核心）+ 数字大屏

| 天 | 任务 | 产出 |
|----|------|------|
| Day8 | IDE子应用搭建 + 项目管理页 | IDE骨架 |
| Day9 | **▲ 编辑器三栏布局** + 组件面板（30+组件展示）| 截图可用 |
| Day10 | react-dnd拖拽：组件从面板拖入画布 | 拖拽可演示 |
| Day11 | react-grid-layout：画布网格布局 + 选中/删除 | 布局功能完成 |
| Day12 | 右侧属性面板：StyleEditor + PropsForm | 属性配置可用 |
| Day13 | Monaco编辑器集成 + 代码/设计模式切换 | 代码模式完成 |
| Day14 | **数字大屏**：全屏布局 + ECharts图表 + Mock实时数据 | 大屏完成 |

### Week 3：模板库 + 代码示例 + 打磨收尾

| 天 | 任务 | 产出 |
|----|------|------|
| Day15 | **▲ 8个应用模板**：内容填充 + 截图 | 模板库完成 |
| Day16 | **▲ 代码示例库**：10个示例页面 | 示例库完成 |
| Day17 | **▲ 组件库截图**：整理30+组件列表，拍截图 | 截图素材 |
| Day18 | 数据分析页 + 数据导出功能 | 数据模块完成 |
| Day19 | 大屏拖拽编辑器 + 布局自定义 | 大屏编辑完成 |
| Day20 | 全局打磨：动画/过渡/响应式/细节优化 | 视觉质量提升 |
| Day21 | 演示脚本准备 + 所有▲截图整理归档 | **交付物完成** |

---

## 八、演示脚本（给评委看的顺序）

1. **登录页** → 展示三种角色登录（体现权限体系）
2. **管理控制台Dashboard** → 数据卡片 + 设备在线率（体现平台规模感）
3. **设备管理** → 设备列表 → 点击设备 → 实时数据变化（体现实时性）
4. **▲ API调试工具** → 选一个接口 → 填参数 → 发请求 → 看响应（**必须截图**）
5. **▲ 低代码工作台** → 从组件库拖一个灯光控制组件到画布 → 配置属性（**必须截图**）
6. **▲ 组件库面板** → 滚动展示全部38种组件（**必须截图，数量截图**）
7. **▲ 应用模板库** → 展示8个模板缩略图（**必须截图**）
8. **数字大屏** → 切换全屏 → 实时图表跳动 → 场景控制（体现视觉冲击力）
9. **▲ 代码示例库** → 展示代码示例列表（**必须截图**）

---

## 九、待后续 Chat 生成的图表清单

本文档生成后，建议在新 Chat 中基于本 MD 生成以下图：

1. **系统整体架构图** — 三层架构（前端子应用 / 共享层 / 后端）
2. **前端模块关系图** — 10大模块依赖关系
3. **角色权限矩阵图** — 三角色 × 功能模块的热力图
4. **路由结构树状图** — 三个子应用的完整路由树
5. **组件库分类图** — 38个组件按分类展示
6. **数据流图** — 设备数据从WebSocket到前端展示的完整链路
7. **招标演示路径图** — 给评委演示的操作顺序流程图
8. **2~3周排期甘特图** — 21天开发任务甘特图

---

*文档版本：v1.0 | 生成时间：2026-04-07 | 适用阶段：招标演示前端开发*
