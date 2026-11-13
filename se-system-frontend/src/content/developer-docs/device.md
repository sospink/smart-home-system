# 设备接入说明

设备接入与管理是平台的基础能力。开发者通常不直接改网关协议层，而是通过设备模型、设备列表、实时状态通道、控制接口和数据服务组合完成业务应用。

## 设备接入对象

| 对象 | 说明 | 页面入口 |
|---|---|---|
| 设备模型 | 定义属性、功能点、事件 | 设备接入与管理 / 设备模型管理 |
| 设备实例 | 具体设备，包含分组、标签、状态和归属工作空间 | 设备接入与管理 / 设备列表 |
| 接入网关 | 展示协议、网关状态、发现和同步动作 | 设备接入与管理 / 设备接入网关 |
| 实时状态 | WebSocket 推送设备状态快照 | 设备接入与管理 / 实时监控面板 |
| 设备访问策略 | 控制用户或应用可访问设备范围 | 用户与权限管理 / 设备访问权限控制 |

## 设备模型建议

设备模型应尽量稳定，避免业务页面直接依赖临时字段。建议使用以下结构组织模型：

| 类型 | 示例 | 说明 |
|---|---|---|
| 属性 | `temperature`、`humidity`、`power` | 可读状态，适合展示和时序分析 |
| 功能点 | `turn_on`、`turn_off`、`set_mode` | 可执行动作，适合远程控制 |
| 事件 | `offline`、`alarm`、`thresholdExceeded` | 适合审计、通知和场景联动 |

## 查询设备列表

```javascript
const response = await fetch("/api/v1/devices?page=1&pageSize=20", {
  headers: {
    Authorization: "Bearer your-access-token",
  },
});
const payload = await response.json();
console.log(payload.data.items);
```

## 订阅实时状态

```javascript
const socket = new WebSocket("ws://localhost:8081/api/v1/ws/device-status?token=your-access-token");

socket.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log("设备状态快照", message);
};

socket.onerror = () => {
  console.error("实时状态通道连接失败");
};
```

实时状态页面会优先展示设备最近上报时间、在线状态和关键属性。信号强度、告警等字段仅在设备或接入网关真实上报时展示；未上报时显示“未上报”，平台不会按在线状态或同步时间推算硬件指标。

## 下发控制指令

```shell
curl -X POST "http://localhost:8081/api/v1/devices/<device_id>/control" \
  -H "Authorization: Bearer your-access-token" \
  -H "Content-Type: application/json" \
  -d '{"command":"turn_on"}'
```

设备控制必须满足三个条件：设备属于当前工作空间、当前用户拥有设备访问范围、当前角色具备控制权限。任何一个条件不满足，都应返回明确中文错误。

## 当前边界

平台已经具备设备模型、设备列表、实时状态通道、远程控制和审计记录。不同协议的真实设备应分别完成接入、状态回读、控制回执和断线恢复联调。

## 排障建议

- 设备不显示：检查当前工作空间、设备归属、筛选条件和访问策略。
- 状态不刷新：检查 WebSocket 连接、后端服务、设备最近同步时间。
- 控制失败：检查角色权限、设备访问范围、设备状态和后端返回的中文错误。
- 数据分析没有曲线：检查设备是否有遥测数据入库，并核对数据来源。
