# 快速入门

本章节面向第一次接入平台的开发者，目标是在一个工作空间内完成账号确认、接口联调、SDK 选择和首个设备查询。文档内容随主平台前端一起构建发布。

## 前置条件

| 条件 | 说明 | 验证方式 |
|---|---|---|
| 平台账号 | 管理员或开发者账号均可阅读文档，具体接口能力受角色权限控制 | 登录后右上角显示当前账号与工作空间 |
| 工作空间 | 设备、应用、数据、权限策略均按当前工作空间隔离 | 顶部身份区显示工作空间名称 |
| 平台 API | 本地开发默认使用 `http://localhost:8081/api/v1` | 打开 API 在线调试工具能加载接口目录 |
| 访问令牌 | 调试和 SDK 示例都需要平台登录后的访问令牌 | 登录后请求头自动携带 `Authorization` |

> 注意：本文档不会要求开发者在前端代码里硬编码真实密钥。示例中的 `your-access-token` 仅是占位符，生产环境应由登录态、服务端代理或安全配置中心注入。

## 推荐接入流程

1. 登录主平台，确认当前工作空间是否正确。
2. 进入“API开放平台 / API在线调试工具”，选择一个只读接口，例如用户列表或设备列表。
3. 点击执行调试，确认响应状态、响应体、响应头和 cURL 示例均可查看。
4. 进入“开发者工具与资源 / 多语言SDK”，选择 JavaScript 或 Python。
5. 复制快速接入代码，在本地项目中替换 `baseURL` 和访问令牌。
6. 首次只调用查询接口，确认分页结构、错误提示和权限边界，再继续接入写操作。

## JavaScript 最小示例

```javascript
const baseURL = "http://localhost:8081/api/v1";
const accessToken = "your-access-token";

async function request(path, options = {}) {
  const response = await fetch(`${baseURL}${path}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${accessToken}`,
      ...(options.headers || {}),
    },
  });

  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload.message || "平台接口调用失败");
  }
  return payload.data;
}

async function main() {
  const devices = await request("/devices?page=1&pageSize=10");
  console.log("设备总数", devices.total);
}

main().catch((error) => {
  console.error("接入失败", error);
});
```

## Python 最小示例

```python
import requests

BASE_URL = "http://localhost:8081/api/v1"
ACCESS_TOKEN = "your-access-token"


def request(path: str):
    response = requests.get(
        f"{BASE_URL}{path}",
        headers={"Authorization": f"Bearer {ACCESS_TOKEN}"},
        timeout=10,
    )
    payload = response.json()
    if response.status_code >= 400:
        raise RuntimeError(payload.get("message", "平台接口调用失败"))
    return payload["data"]


devices = request("/devices?page=1&pageSize=10")
print("设备总数", devices["total"])
```

## 常见第一步问题

- 如果接口返回 `401`，优先重新登录，确认访问令牌没有过期。
- 如果接口返回 `403`，说明当前账号角色或工作空间权限不足，应联系管理员调整角色或设备访问策略。
- 如果设备列表为空，先确认当前工作空间和设备接入状态。
- 如果本地前端页面可打开但接口失败，先检查后端服务、数据库、Redis 和反向代理配置。
