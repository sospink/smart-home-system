# 工业级全屋智能中枢控制系统 Python SDK

这是平台提供的本地 Python SDK 源码包，用于简化 `/api/v1` 接口调用。当前包支持本地安装，不代表已经发布到 pip 公共仓库。

## 安装

解压后在业务项目中执行：

```shell
pip install ./smart-home-sdk-python
```

也可以直接在本目录执行快速验证：

```shell
python3 -m py_compile smart_home_sdk/*.py examples/quickstart.py
SMART_HOME_BASE_URL="http://localhost:8081/api/v1" \
SMART_HOME_ACCESS_TOKEN="your-access-token" \
python3 examples/quickstart.py
```

接口默认使用当前登录会话中的工作空间。如需切换，可先查询工作空间列表，再传入目标工作空间的数值 ID：

```python
workspaces = client.workspaces.list(page=1, page_size=20)
client.workspaces.switch(workspaces["items"][0]["id"])
```

## 最小示例

```python
from smart_home_sdk import SmartHomeClient

client = SmartHomeClient(
    base_url="http://localhost:8081/api/v1",
    access_token="your-access-token",
)

devices = client.devices.list(page=1, page_size=20)
print("设备数量", devices["total"])
```

## 已封装能力

- `auth.login(username, password)`
- `auth.refresh(refresh_token)`
- `devices.list(**params)`
- `devices.get(device_id)`
- `devices.control(device_id, command)`
- `data.query(**params)`
- `data.analytics(**params)`
- `releases.list(**params)`
- `audit.logs()`
- `workspaces.list(**params)`
- `workspaces.switch(workspace_id)`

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
