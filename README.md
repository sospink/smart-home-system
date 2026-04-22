# smart-home-system

工业级全屋智能中枢控制系统项目仓库。

本项目面向“合同条款驱动交付”，目标不是单纯完成页面数量，而是围绕 57 条合同参数形成可演示、可截图、可验收的完整平台能力。当前仓库已经包含主平台前端、主平台后端、GoView 大屏子系统、项目文档和常用开发脚本。

## 1. 项目概览

平台当前围绕以下 10 个核心模块建设：

- 设备接入与管理
- BaaS 服务层
- API 开放平台
- 应用开发工作台
- 应用管理与发布
- 智慧家居数字大屏
- 开发者工具与资源
- 应用模板库
- 数据服务与分析
- 用户与权限管理

当前阶段定位：
- Phase 1：页面级能力收口与验收材料完善
- Phase 2：非硬件依赖的真实 API 与后端能力闭环
- 后置阶段：EMQX / Zigbee2MQTT / 真实设备联调

当前仓库状态：
- 主平台前端已覆盖 Admin / IDE / Screen 三条主线
- 主平台后端已覆盖认证、权限、设备、BaaS、模板、发布、API 平台等核心接口
- GoView 已作为数字大屏独立子系统接入主平台
- 项目文档、合同台账、开发计划、验收卡已建立完整体系

## 2. 仓库结构

```text
smart-home-system/
├── AGENTS.md                 # 项目最高优先级约束
├── README.md                 # 仓库总说明
├── Makefile                  # 根目录常用命令入口
├── docs/                     # 合同、架构、计划、进度、验收文档
├── scripts/                  # 本地开发/部署辅助脚本
├── deploy/                   # 部署相关配置
├── se-system-frontend/       # React + Vite 主平台前端
├── se-system-backend/        # Go + Gin 主平台后端
├── se-goview-frontend/       # GoView 数字大屏子系统前端
├── skills/                   # 项目内技能与知识沉淀
└── skills-lock.json          # 技能锁定文件
```

各目录职责说明：

- `se-system-frontend/`
  - 主平台前端
  - 技术栈：Vite + React 19 + TypeScript + Ant Design Pro + Zustand + TanStack Query
  - 承担管理控制台、应用开发工作台、API 开放平台等核心页面

- `se-system-backend/`
  - 主平台后端
  - 技术栈：Go 1.25 + Gin + GORM + MySQL + Redis + MinIO
  - 承担认证鉴权、业务接口、注册中心、BaaS、数据服务、模板、发布链路等

- `se-goview-frontend/`
  - 数字大屏独立子系统前端
  - 当前用于承接 GoView 设计器、预览页和大屏项目管理能力

- `docs/`
  - 项目唯一正式文档中心
  - 包含合同参数、合同主台账、开发计划、当前状态、专项验收卡、接手说明等

- `scripts/`
  - 根目录开发脚本
  - 支持前后端一键启动、停止、重启、状态查看、日志查看、远程 MinIO 管理

## 3. 技术架构

### 3.1 主平台前端

- React 19
- TypeScript
- Vite
- Ant Design Pro / Ant Design / ProComponents
- Zustand
- TanStack Query
- Puck
- Monaco Editor
- Apache ECharts

### 3.2 主平台后端

- Go 1.25
- Gin
- GORM
- MySQL 8.x
- Redis
- MinIO
- Casbin
- JWT
- WebSocket

### 3.3 数字大屏子系统

- GoView 独立部署方案
- 主平台提供项目入口、单点跳转和验收路径
- GoView 子系统承接设计器、预览和发布画布能力

## 4. 本地开发

### 4.1 一键启动

在仓库根目录执行：

```bash
make dev-up
```

常用命令：

```bash
make dev-status
make dev-logs
make dev-down
make dev-restart
```

命令说明：

- `make dev-up`：启动前后端开发环境
- `make dev-status`：查看服务状态与健康检查
- `make dev-logs`：查看运行日志
- `make dev-down`：停止服务
- `make dev-restart`：重启服务

日志默认位于：

```text
.runtime/logs/
```

如需查看单端日志：

```bash
./scripts/dev-logs.sh backend
./scripts/dev-logs.sh frontend
```

### 4.2 前端单独运行

```bash
cd se-system-frontend
pnpm install
pnpm dev
```

构建校验：

```bash
pnpm build
```

### 4.3 后端单独运行

```bash
cd se-system-backend
go run ./cmd/server
```

测试校验：

```bash
go test ./...
```

## 5. 当前交付重点

当前已重点收口的能力包括：

- API 开放平台 V1
  - REST 真调试
  - WebSocket 在线监听
  - MQTT 平台内调试台
  - 统一文档中心
  - 注册中心驱动的数据源

- 应用开发工作台
  - 真实在线 IDE 接入
  - Puck 低代码编辑器
  - 可视化页面设计工具
  - 32 种常用 UI 组件卡片墙
  - 智能家居专用组件区
  - 实时预览页

- 应用管理与发布
  - 项目管理
  - 版本控制
  - 应用打包
  - 应用发布
  - 域名分配
  - 应用分享

- BaaS 与数据服务
  - 云端数据库
  - 对象存储
  - 定时任务
  - 云函数
  - 数据采集 / 查询 / 统计 / 导出 / 可视化

- 数字大屏
  - 主平台入口页
  - GoView 设计器 / 预览链路
  - 智慧家居专属组件扩展

## 6. 文档入口

建议按以下顺序阅读：

1. [项目接手指南](./docs/00-项目入口/项目接手指南.md)
2. [项目文档总览](./docs/README.md)
3. [合同主台账](./docs/01-合同与验收/合同主台账.md)
4. [项目当前状态](./docs/03-规划与进度/项目当前状态.md)
5. [开发计划](./docs/03-规划与进度/DEVELOPMENT_PLAN.md)
6. [项目约束](./AGENTS.md)

如果你要判断“某条合同现在到底做到哪一步”，请优先看：

- `docs/01-合同与验收/合同主台账.md`

如果你要判断“当前阶段正在推进什么”，请优先看：

- `docs/03-规划与进度/项目当前状态.md`
- `docs/03-规划与进度/DEVELOPMENT_PLAN.md`

## 7. 协作规则

本项目采用“合同驱动开发 + 最小文档维护”规则：

- 开发前先对照合同条款和主台账
- 页面完成前先过页面完成定义模板
- 截图项交付前先过专项验收卡
- 阶段性推进后同步更新核心文档
- 不新增无合同依据的一级模块
- 页面能力表达优先通过真实功能和交互体现，不依赖显式合同说明文案

最少维护的 3 份核心文档：

- `docs/03-规划与进度/项目当前状态.md`
- `docs/03-规划与进度/DEVELOPMENT_PLAN.md`
- `docs/01-合同与验收/合同主台账.md`

## 8. 当前仓库说明

当前仓库已经完成首轮初始化并纳入：

- 主平台前端
- 主平台后端
- GoView 子系统前端
- 项目文档
- 常用脚本与部署文件

默认未纳入版本控制的内容包括：

- 本地运行日志与运行态目录
- `node_modules`、`dist`、`.vite` 等构建产物
- 本地上传文件与缓存目录
- 参考资料目录与本地工具目录

## 9. 后续建议

如果继续推进仓库治理，建议优先做：

- 补充 GitHub 仓库首页截图与模块示意图
- 增加开发环境初始化说明
- 增加前后端环境变量模板说明
- 增加“如何做一次验收复核”的标准流程
- 继续把 `页面完成` 条款推进到 `条款完成` / `验收通过`

---

如需进入具体开发，请先阅读 `AGENTS.md` 与 `docs/README.md`。
