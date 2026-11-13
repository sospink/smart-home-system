# API 文档

平台 API 以 `/api/v1` 为统一前缀，面向设备、BaaS、应用管理、数据服务、权限审计等模块提供接口能力。开发者优先通过“API开放平台 / API在线调试工具”验证请求，再把可用请求迁移到 SDK 或业务服务中。

## 通用响应结构

```json
{
  "message": "查询成功",
  "data": {}
}
```

列表类接口通常返回分页结构：

```json
{
  "items": [],
  "total": 0,
  "page": 1,
  "page_size": 20
}
```

## 常见查询参数

| 参数 | 类型 | 说明 |
|---|---|---|
| `page` | number | 当前页，从 1 开始 |
| `pageSize` | number | 每页条数，前端常用 10 或 20 |
| `keyword` | string | 关键字搜索，具体匹配字段由接口定义 |
| `status` | string | 状态筛选 |
| `deviceId` | number | 设备 ID |
| `startAt` / `endAt` | string | ISO 8601 时间范围 |

## REST 调用规范

| 方法 | 用途 | 示例 |
|---|---|---|
| `GET` | 查询列表或详情 | `GET /devices` |
| `POST` | 创建资源或执行动作 | `POST /devices/{id}/control` |
| `PUT` | 更新资源 | `PUT /baas/functions/{id}` |
| `DELETE` | 删除资源 | `DELETE /baas/functions/{id}` |

写操作必须具备失败提示，后端返回中文错误原因；设备控制、场景执行和删除等操作应在执行前确认目标对象。

## 在线调试建议

1. 先选择只读接口，确认认证和工作空间上下文有效。
2. 再选择写接口，确认请求体结构、权限和错误反馈。
3. 复制 cURL 作为接口验收记录。
4. 把调试结果与审计日志对照，确认关键操作可追溯。

## WebSocket 与 MQTT 边界

WebSocket 设备状态通道可用于平台内实时状态展示。MQTT 页面提供 Topic、QoS、报文、连接测试、真实发布和限时订阅；执行入口会按当前部署环境的 Broker 实时探测结果启用或禁用。Broker 发布成功只证明消息已进入通道，真实设备是否执行仍以设备回执和状态回读为准。

## 错误处理示例

```typescript
type ApiResponse<T> = {
  message: string;
  data: T;
};

async function request<T>(url: string): Promise<T> {
  const response = await fetch(url);
  const payload = (await response.json()) as ApiResponse<T>;
  if (!response.ok) {
    throw new Error(payload.message || "接口调用失败");
  }
  return payload.data;
}
```
