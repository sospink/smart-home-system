# se-system-frontend

前端桌面端工程，当前已完成以下内容：

- Vite + React + TypeScript 初始化
- React Router v6 路由框架
- Ant Design Pro + Ant Design + ProComponents 布局基线
- Admin / IDE / Screen 三套入口壳
- 登录页
- 用户账号管理页首轮联调
- 设备列表页首轮联调
- API 在线调试工具
- 代码示例库
- 应用模板库

## 本地启动

```bash
npm install
npm run dev
```

默认访问地址：

- `http://localhost:8081`

## 本地联调说明

- Vite 已代理 `/api` 到 `http://127.0.0.1:8082`
- 后端服务启动后，前端会直接通过 `/api/v1/*` 发起请求
- 当前优先联调接口：
  - `POST /api/v1/auth/login`
  - `GET /api/v1/users`
  - `GET /api/v1/devices`

## 下一步

- 补 WebSocket 实时推送
- 继续把用户页、设备页补到完整验收版
- 继续强化 `▲21 / ▲41 / ▲42` 的现场演示动作
