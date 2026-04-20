# SMART-HOME-SYSTEM

工业级全屋智能中枢控制系统项目工作区。

## 当前状态

- 当前仓库已完成 **57 条合同页面级能力覆盖**
- 当前阶段已重构为：
  - `Phase 1`：页面级能力收口与验收材料完善
  - `Phase 2`：非硬件依赖的真实 API 接入与真实后端接口闭环
  - `后置阶段`：硬件协议 / MQTT / 真实设备联调
- `se-system-frontend` 已完成 **Admin / IDE / Screen 三套入口与主要业务页面落地**
- `se-system-backend` 已完成 **认证、权限、用户 / 设备基础接口，以及 BaaS / 数据 / 模板 / 发布等首轮 API 注册**
- 已完成合同约束、验收机制、开发计划与接手文档整理
- 后续开发将严格按照合同条款、页面完成定义和截图验收卡推进

## 先看哪里

1. [项目接手指南](./docs/00-项目入口/项目接手指南.md)
2. [项目文档总览](./docs/README.md)
3. [项目约束](./AGENTS.md)
4. [当前项目状态](./docs/03-规划与进度/项目当前状态.md)

## 目录说明

- `AGENTS.md`：项目最高优先级约束文件
- `docs/`：项目文档中心，包含合同、架构、计划、进度、接手说明
- `se-system-frontend/`：前端项目目录，已完成主路由、核心页面与阶段一/二文档口径对应的前端能力
- `se-system-backend/`：后端项目目录，已完成基础认证权限与多类业务 API 注册，后续重点推进真实闭环
- `skills/`、`.agents/skills/`：本项目可用技能与项目级技能
- `awesome-design-md/`、`design-md-library/`：设计灵感参考资料，不作为后台规范替代品

## 协作要求

- 开发前先对照合同条款和主台账
- 页面完成前先过页面完成定义模板
- 截图项交付前先过截图项专项验收卡
- 阶段性推进后同步更新“当前项目状态”和开发计划
- 当前主线默认不再新增 Mock 页面专项；硬件协议相关事项需在条件明确后单独排期

## 一键启动

在项目根目录执行：

```bash
make dev-up
```

常用命令：

```bash
make dev-status
make dev-logs
make dev-down
make dev-restart
make remote-minio-status
make remote-minio-logs
```

说明：

- `make dev-up`：一键启动前后端
- `make dev-status`：查看前后端运行状态与健康检查
- `make dev-logs`：实时查看前后端日志
- `make dev-down`：停止前后端服务
- `make dev-restart`：重启前后端服务
- `make remote-minio-deploy`：远程部署 MinIO（需先设置 `REMOTE_HOST`、`REMOTE_PASSWORD`、`MINIO_ROOT_PASSWORD`）
- `make remote-minio-status`：查看远程 MinIO 运行状态
- `make remote-minio-logs`：跟随查看远程 MinIO 日志
- 日志目录：`.runtime/logs/`
- 若只看单端日志，可执行：`./scripts/dev-logs.sh backend` 或 `./scripts/dev-logs.sh frontend`

## 远程 MinIO

当前已在云服务器 `42.240.132.79` 上完成 MinIO 首次部署：

- API：`http://42.240.132.79:9000`
- 控制台：`http://42.240.132.79:9001`
- 部署方式：官方 MinIO 二进制 + systemd
- 已创建桶：
  - `smart-home-assets`
  - `smart-home-packages`
  - `smart-home-templates`
  - `smart-home-uploads`

后续如需重复部署或查看日志，可直接执行：

```bash
REMOTE_HOST=42.240.132.79 REMOTE_PASSWORD='***' MINIO_ROOT_PASSWORD='***' make remote-minio-deploy
REMOTE_HOST=42.240.132.79 REMOTE_PASSWORD='***' make remote-minio-status
REMOTE_HOST=42.240.132.79 REMOTE_PASSWORD='***' make remote-minio-logs
```

## 最小同步规则

- 日常只维护 3 份进度文档，不再额外铺很多状态文件
- `项目当前状态.md`：每次阶段性推进后更新
- `DEVELOPMENT_PLAN.md`：只有计划、优先级、阶段变化时更新
- `合同主台账.md`：只有合同条款状态变化时更新

# smart-home-system
