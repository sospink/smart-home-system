# 工业级全屋智能中枢控制系统 JavaScript SDK

这是平台提供的本地 JavaScript SDK 源码包，用于简化 `/api/v1` 接口调用。当前包支持本地安装，不代表已经发布到 npm 公共仓库。

## 安装

解压后在业务项目中执行：

```shell
npm install ./smart-home-sdk-js
```

也可以直接在本目录执行快速验证：

```shell
npm run check
SMART_HOME_BASE_URL="http://localhost:8081/api/v1" \
SMART_HOME_ACCESS_TOKEN="your-access-token" \
npm run quickstart
```

接口默认使用当前登录会话中的工作空间。如需切换，可先查询工作空间列表，再传入目标工作空间的数值 ID：

```javascript
const workspaces = await client.workspaces.list({ page: 1, pageSize: 20 });
await client.workspaces.switch(workspaces.items[0].id);
```

## 最小示例

```javascript
import { SmartHomeClient } from "@smart-home/sdk";

const client = new SmartHomeClient({
  baseURL: process.env.SMART_HOME_BASE_URL,
  accessToken: process.env.SMART_HOME_ACCESS_TOKEN,
});

const devices = await client.devices.list({ page: 1, pageSize: 20 });
console.log("设备数量", devices.total);
```

## 已封装能力

- `auth.login(username, password)`
- `auth.refresh(refreshToken)`
- `devices.list(params)`
- `devices.get(deviceId)`
- `devices.control(deviceId, command)`
- `data.query(params)`
- `data.analytics(params)`
- `releases.list(params)`
- `audit.logs()`
- `workspaces.list(params)`
- `workspaces.switch(workspaceId)`

## 设备控制说明

`devices.control` 会调用真实设备控制接口。执行前必须确认设备 ID、当前账号权限和工作空间范围。

支持的控制指令：

- `turn_on`
- `turn_off`
- `disable`
- `enable`
- `reboot`

## 边界说明

本包不包含真实密钥，不会绕过平台认证、角色权限和工作空间隔离。生产环境应由服务端或登录态安全注入访问令牌。
