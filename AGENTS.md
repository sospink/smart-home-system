# AGENTS.md
## Scope
适用于当前目录及所有子目录。

## 强制规则（Hard Rules）
- 文件编码必须 UTF-8；日志/异常信息/注释必须使用中文
- 仅改与需求直接相关文件；非直接相关问题只在最终响应指出
- 保持现有代码风格，不做无关重构
- 若为后端项目则编辑函数时需作合理中文注释（总体概述 + 函数体内的注释）
- 禁止编辑项目目录外的文件
- 讨论方案时若无特别说明请尽量给最简方案，并指出潜在问题
- 禁止在前端代码中硬编码任何 API 密钥或敏感凭证
- 尽可能的在修改文件时不要出现通过删除整个文件再重新创建整个文件的方式完成文件修改
- 前端默认必须遵循 **Ant Design Pro + Ant Design + ProComponents** 官方设计规范；非白名单场景禁止产出脱离 Ant 体系的页面
- 白名单例外仅限 `Monaco Editor`、`Apache ECharts`、`react-grid-layout`、`Puck`、`react-flow`、拖拽画布 / 可视化编排内核；且仅允许内核例外，不允许整页例外
- 即使使用白名单例外组件，页面外层容器、标题区、筛选区、表单区、弹层区、工具栏、属性面板仍必须优先使用 Ant Design Pro / ProComponents
- 前端所有标题、按钮、标签、表格列、描述项、工具栏、操作区文本必须优先保持 **横向展示**；禁止出现逐字换行、竖排文字或看似竖排的窄列渲染，超长内容必须通过列宽、单行省略、Tooltip、copyable、Tag 分组等方式优化
- 当前端表格、描述列表、筛选区、卡片区出现超宽内容时，必须优先提供 **容器级横向滚动** 或表格内部横向滚动；禁止让整页内容被固定侧边栏顶出视口后再依赖浏览器页面级错位滚动
- `Tailwind CSS` 仅允许用于局部布局辅助或白名单内核区域，不得主导页面视觉；`shadcn/ui` 不作为默认业务页面组件来源
- `awesome-design-md` / `design-md` 仅可作为灵感参考，不得覆盖后台、工作台、数字大屏的 Ant Design Pro 基线规范
- 每次完成阶段性工作后，必须同步更新 `docs/03-规划与进度/项目当前状态.md` 与相关计划文档
- 进度文档遵循 **最小维护原则**：优先更新少量核心文档，禁止为同一件事重复维护多份状态说明

## 合同参数约束（最高优先级）
> **所有开发必须以合同参数为第一准则。** 功能命名、页面路径、导航菜单、数量指标必须与合同文字严格一致。
> 完整合同参数见 `docs/01-合同与验收/工业级全屋智能中枢控制系统合同参数.md`，开发任何功能前必须先对照该文件确认条款编号。

### 真实交付闭环与“伪100%”审查（强制执行）

> 后期交付阶段禁止再按“页面存在 / 演示数据能看 / 口头说明完整”认定完成。每个功能模块必须按合同参数逐条证明 **平台侧前后端闭环**，硬件相关能力再单独标记为 **线下硬件联调专项**。

#### 1. 模块 Review 固定步骤
- 先对照 `docs/01-合同与验收/合同主台账.md`，列出本模块覆盖的合同条款、页面路由、接口、数据表、权限点、验收动作
- 再检查前端页面是否能从导航进入、能操作、能反馈成功/失败、能展示空态/加载态/错误态
- 再检查后端是否具备路由、Handler、Service、Model、AutoMigrate、权限拦截、数据隔离、错误返回
- 再检查数据是否真实落库或真实调用外部服务；样例数据只能作为初始化数据，不得冒充真实硬件或真实业务结果
- 最后补测试证据：后端服务/接口测试、前端构建或 E2E、人工黑盒验收路径，至少覆盖一条专家可执行完整流程

#### 2. “平台侧闭环完成”最低标准
- 页面入口、页面标题、按钮文案、表格列、详情区必须与合同参数和导航模块一致
- 用户能完成至少一条完整业务路径：查询 / 新增 / 编辑 / 删除 / 执行 / 发布 / 导出 / 控制等动作之一
- 前端动作必须调用真实接口，后端必须有真实路由和服务逻辑，不能只靠本地数组、静态 JSON、假延时或只改前端状态
- 写操作必须落库或写入真实服务，并具备失败提示；读操作必须能从真实数据源读取，不得只展示硬编码结果
- 涉及租户、角色、设备访问范围、应用归属的数据必须验证隔离逻辑，不能跨工作空间读写
- 涉及关键操作的模块必须能形成审计、事件、日志或执行记录，便于专家追溯
- 代码层必须补齐迁移、种子数据、错误处理和测试；不能出现“服务已写但没有路由”“模型已写但没有迁移”“前端有按钮但接口不存在”

#### 3. “伪100%实现”红线
- 只有菜单、卡片、统计数字或说明文案，没有可执行动作
- 前端按钮只改变本地状态，没有真实请求、真实持久化或真实错误反馈
- 后端 Service 已存在但未注册 HTTP 路由，或路由存在但只返回固定成功
- Model 已定义但未加入 AutoMigrate，导致新环境运行缺表
- 用 `mock`、`demo`、`演示驱动`、随机数、硬编码统计值冒充最终真实能力
- 设备数、绑定数、容量、刷新频率等验收指标按近似字段或静态值展示，不能追溯到真实数据来源
- 页面能看但缺少详情、删除、远程控制、导出、发布、回滚、失败态等合同要求的关键闭环动作
- 没有跨租户 / 角色权限 / 设备访问范围测试，却声称权限类条款完成
- 没有任何自动化测试、接口测试或人工验收脚本，却把 L3 条款标记为 `验收通过`

#### 4. 硬件相关条款的定性
- 硬件型号未锁定时，可以先完成 **平台侧闭环**：协议抽象、接入事件、设备发现、状态同步、控制指令、控制回执、遥测入库、错误处理、权限拦截
- 平台侧闭环完成不等于真实硬件已接入；文档和汇报必须明确写成“线下真实硬件绑定与现场联调后置”
- 设备、MQTT、Zigbee2MQTT、EMQX、时序库等条款不得用平台内调试台或样例设备冒充真实硬件联调完成
- 真实硬件到场后，必须按“接入、状态上报、指令下发、断线恢复、审计记录、截图证据”逐台验收

#### 5. 完成前强制核验
- 任意模块声称 `条款完成` 前，必须运行与改动相关的构建/测试；后端默认 `go test ./...`，前端默认 `pnpm -C se-system-frontend build`，必要时追加 lint / E2E
- 任意模块声称 `平台侧闭环完成` 前，必须搜索并解释本模块残留的 `mock`、`demo`、`演示`、硬编码指标、固定成功返回
- 任意模块状态升级后，必须同步更新 `docs/03-规划与进度/项目当前状态.md`、`docs/03-规划与进度/DEVELOPMENT_PLAN.md` 和必要的 `docs/01-合同与验收/合同主台账.md`

### 导航模块名称（必须与合同第1条完全一致，不可改名、拆分、合并）
1. 设备接入与管理
2. BaaS服务层
3. API开放平台
4. 应用开发工作台
5. 应用管理与发布
6. 智慧家居数字大屏
7. 开发者工具与资源
8. 应用模板库
9. 数据服务与分析
10. 用户与权限管理

### 可量化硬指标（验收逐条核查）
| 条款 | 指标 | 必须达标 |
|---|---|---|
| 第10条 | 设备状态数据刷新频率 | >5秒 |
| 第12条 | 单应用数据存储容量 | ≥10GB |
| 第13条 | 单应用对象存储空间 | ≥50GB |
| 第14条 | 定时任务精度 | ≥分钟级 |
| 第15条 | 单函数执行时间上限 | ≤60秒 |
| ▲第26条 | UI组件库组件数量 | ≥30种 |
| 第29条 | 单用户可创建应用数量 | ≥20个 |
| 第36条 | 大屏数据刷新频率 | ≥1秒 |
| 第39条 | 多语言SDK | ≥JavaScript + Python |
| ▲第42条 | 预置应用模板数量 | ≥8个 |
| 第43条 | 模板覆盖场景 | 智能照明、环境监测、能源管理、安防监控、场景联动 |
| 第48条 | 时序数据保留期限 | ≥6个月 |
| 第51条 | 数据可视化图表类型 | ≥10种 |
| 第54条 | 角色类型 | ≥管理员 + 开发者 |

### ▲ 截图项（投标必须提供功能截图，开发优先级最高）
| 条款 | 页面路径 | 截图要点 |
|---|---|---|
| ▲第21条 | `/admin/api/debugger` | API在线调试工具：发送请求 + 查看响应 |
| ▲第25条 | `/ide/editor` | 低代码开发：拖拽组件 + 属性配置 + 预览 |
| ▲第26条 | `/ide/components` | UI组件库：≥30种组件网格展示 |
| ▲第41条 | `/admin/developer/examples` | 代码示例库：场景列表 + 代码预览 |
| ▲第42条 | `/ide/templates` | 应用模板库：≥8个模板卡片 |

### 数字大屏实现约束（合同第35/36/37/38条）

> **架构定论（已确认，不可推翻）**：数字大屏模块采用 **GoView 独立部署 + 主平台嵌入入口** 方案。
> GoView（gitee.com/dromara/go-view，MIT License，Vue3）作为独立前端项目 `se-goview-frontend` 单独运行，主平台 React 应用只提供入口跳转页。

**整体架构：**
```
主平台 React（se-system-frontend）
  └── /screen/* 页面  →  展示 GoView 项目列表 + window.open() 跳转 GoView

GoView 独立前端（se-goview-frontend）
  └── Vue3 + ECharts，master-fetch 分支，配置后端地址指向主平台后端

主平台后端 Go（se-system-backend）
  └── 新增 /api/goview/* 路由，实现 GoView 所需 12 个接口
  └── 新增 4 张 GoView 专用表（复用已有 MySQL）
```

**GoView 后端接口（12个，全部实现在 se-system-backend 内）：**

| 分组 | 方法 | 路径 | 鉴权 |
|------|------|------|------|
| 系统 | POST | `/api/goview/sys/login` | 否 |
| 系统 | GET | `/api/goview/sys/logout` | 否 |
| 系统 | GET | `/api/goview/sys/getOssInfo` | 否 |
| 系统 | POST | `/api/goview/sys/register` | 否 |
| 项目 | POST | `/api/goview/project/create` | 是 |
| 项目 | POST | `/api/goview/project/edit` | 是 |
| 项目 | DELETE | `/api/goview/project/delete` | 是 |
| 项目 | GET | `/api/goview/project/list` | 是 |
| 项目 | PUT | `/api/goview/project/publish` | 是 |
| 项目 | POST | `/api/goview/project/upload` | 是 |
| 项目 | GET | `/api/goview/project/getData` | **否** |
| 项目 | POST | `/api/goview/project/save/data` | 是 |

**GoView 数据表（新增，加入 AutoMigrate）：**
- `t_goview_project`：大屏项目（id, projectName, state, indexImage, remarks, createUserId, isDelete）
- `t_goview_project_data`：画布 JSON 数据（projectId, content text）
- `t_sys_file`：上传文件记录（virtualKey, relativePath, absolutePath, fileName, fileSize, fileSuffix）
- GoView 登录可复用现有 `users` 表，无需新建用户表

**统一响应格式（GoView 前端要求）：**
```json
{ "code": 200, "data": {}, "message": "success" }
```
Token 方式：login 响应中包含 `tokenName`（Header key）和 `tokenValue`，后续请求从 Header 读取验证。

**主平台 React 入口页改造（se-system-frontend /screen/*）：**
- `screen-dashboard-list-page.tsx`：改为展示 GoView 项目列表（调用 `/api/goview/project/list`），提供"新标签页设计"和"新标签页预览"按钮
- `screen-overview-page.tsx`、`screen-layout-editor-page.tsx`：**废弃并删除**，功能由 GoView 完全替代
- 原有 `features/screen/` 目录下的壳层代码全部废弃删除

**GoView 前端项目（se-goview-frontend）：**
- 克隆自 `master-fetch` 分支：`https://gitee.com/dromara/go-view`
- 配置 `.env` 中 `VITE_APP_BASE_URL` 指向主平台后端地址
- 独立 `pnpm dev`（端口 3001）/ `pnpm build` 后部署为静态站点
- 目录位于 `smart-home-system/se-goview-frontend/`

**数字孪生：** 合同57条全文无此词，**不在本项目范围，禁止引入**。

### 开发行为约束
- 新建页面/功能时必须注明对应的合同条款编号（如 `// 合同第8条：设备注册、分组、标签、状态监控、远程控制`）
- 页面标题、面包屑、菜单项的中文名称必须与合同原文一致，不可自行改写
- 新增或修改功能时，禁止引入合同未提及的额外模块或导航项
- 数量指标（组件≥30、模板≥8、图表≥10等）在界面上必须能被直接数出来
- 开发进度须同步更新 `docs/03-规划与进度/项目当前状态.md` 与 `docs/03-规划与进度/DEVELOPMENT_PLAN.md`
- 详细开发计划和条款-页面映射关系见 `docs/03-规划与进度/DEVELOPMENT_PLAN.md`
- 项目文档总入口见 `docs/README.md`，同事接手优先看 `docs/00-项目入口/项目接手指南.md`
- 状态同步最少只维护这 3 份：
  - `docs/03-规划与进度/项目当前状态.md`：阶段状态、风险、下一步
  - `docs/03-规划与进度/DEVELOPMENT_PLAN.md`：阶段计划与里程碑变化
  - `docs/01-合同与验收/合同主台账.md`：合同条款状态变化
- 若只是普通实现细节变化，不额外新增说明文档；只有当阶段、条款状态或验收口径变化时才更新对应文档

## 前端技术栈（se-system-frontend）
- **框架**：Vite + React + TypeScript
- **路由**：React Router v6
- **状态管理**：Zustand（设备实时状态）+ TanStack Query（服务端数据缓存）
- **实时通信**：原生 WebSocket / MQTT.js
- **图表库**：Apache ECharts（折线/柱/饼/仪表盘/热力图）
- **UI 组件库**：Ant Design Pro + Ant Design + ProComponents
- **低代码页面设计器**：Puck（measuredco/puck，MIT，React 原生，替代 craft.js）
- **大屏拖拽布局**：react-grid-layout
- **场景联动编排**：react-flow
- **在线 IDE**：Monaco Editor
- **二维码生成**：qrcode.react
- **开发者文档站**：VitePress
- **已安装 Skills**（位于 `.agents/skills/`）：
  - `ant-design`：antd 6.x / Ant Design Pro 5 / ProComponents 决策指南，含 `@ant-design/cli` 本地查询工作流
  - `antd`：`@ant-design/cli` 完整使用指南（info / demo / doc / token / lint / migrate / usage）
  - `ant-design-react`：Ant Design React 组件用法、示例、API 参考
  - `vercel-react-best-practices`：React 性能优化 45 条规则
  - `frontend-design`：前端视觉风格 + 设计 token 体系
- **设计参考**：`../awesome-design-md/` 仅用于灵感参考，不作为后台规范替代品
- **适配范围**：纯桌面端，最低宽度 1280px，不做移动端适配
- **产出的 H5 应用**：由平台低代码工作台生成，是平台的输出物，不是平台本身

## 前端实现约束（se-system-frontend）
- **默认页面框架**：`ProLayout`、`PageContainer`
- **列表检索页**：优先 `ProTable`、`QueryFilter`、`LightFilter`
- **新增 / 编辑页**：优先 `ProForm`、`ModalForm`、`DrawerForm`、`StepsForm`
- **详情展示页**：优先 `ProDescriptions`、`Descriptions`
- **卡片分区页**：优先 `ProCard`、`StatisticCard`、`Card`
- **反馈与弹层**：优先 `Modal`、`Drawer`、`Message`、`Notification`
- **文本排版兜底**：表格表头、表格单元格、描述项、按钮文案、操作链接、标签文字默认按横向单行处理；超长文本优先使用 `ellipsis + Tooltip`、`copyable`、明确列宽和操作分组，不允许依赖默认换行把汉字挤成竖排
- **超宽布局兜底**：列表页、详情页、打包发布页、权限配置页等出现超宽内容时，优先让 `ProTable` / `Descriptions` / 内容容器本身支持横向滚动，避免固定侧边栏与内容区发生遮挡或顶出
- **宽表标准交互**：字段较多的 `ProTable` 必须优先使用 `scroll.x` 提供表格内部左右滑动，并将“操作”列配置为 `fixed: 'right'`；默认禁止通过 `scroll.y` 制造列表内部竖向滚动条
- 若社区 skill、项目内 skill、记忆与官方文档冲突，以 **官方 `ant-design` skill 与 Ant Design 官方文档** 为准

## 后端技术栈（se-system-backend）
- **语言**：Go
- **Web 框架**：Gin
- **ORM**：GORM（AutoMigrate 自动同步表结构）
- **主数据库**：MySQL 8.x
- **时序数据库**：InfluxDB OSS（Apache-2.0，对应合同第48条，替代 MySQL 分表方案）
- **缓存**：Redis（设备实时状态、JWT Token）
- **MQTT Broker**：EMQX 开源版（BSL-1.1，自用部署无限制）
- **WebSocket**：gorilla/websocket
- **MQTT 客户端**：paho.mqtt.golang（EPL-2.0）
- **定时任务**：gocron（MIT，对应合同第14条）
- **对象存储**：MinIO（AGPL-3.0，自用部署无限制，对应合同第13条 ≥50GB）
- **协议接入**：Zigbee2MQTT（GPL-3.0，对应合同第6条）
- **数据导出**：excelize（BSD-3，Excel/CSV 导出，对应合同第52条）
- **部署**：Docker Compose（本地 + 云端两套配置）
- **认证**：golang-jwt/jwt + Redis（Token 存储 / 黑名单）
- **授权**：Casbin（RBAC + 多租户域模型）
- **审计**：Gin 中间件拦截 → 写 MySQL audit_log 表
- **API 文档 + 调试**：Scalar（MIT，现代化 OpenAPI UI，对应合同第20、▲21条）
- **配置管理**：Viper（yaml + 环境变量，支持本地/云端两套配置）
- **日志**：uber-go/zap（结构化日志）
- **参数校验**：go-playground/validator

## 后端 Skills（se-system-backend）
> 已安装于 `.agents/skills/`，Codex 开发时自动加载

- **cxuu/golang-skills**（20个）：Go 习惯用法、错误处理、并发、接口、测试等
- **samber/cc-skills-golang**（35个）：架构/数据库/安全/可观测性等
  - ⚠️ 其中 `golang-database` skill 推荐 sqlx，**本项目强制使用 GORM**，忽略该建议
- **JetBrains/go-modern-guidelines**（1个）：Go 1.21+ 现代语法规范
