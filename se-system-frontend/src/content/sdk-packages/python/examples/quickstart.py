import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from smart_home_sdk import SmartHomeClient


base_url = os.getenv("SMART_HOME_BASE_URL", "http://localhost:8081/api/v1")
access_token = os.getenv("SMART_HOME_ACCESS_TOKEN")

if not access_token:
    raise RuntimeError("请先设置 SMART_HOME_ACCESS_TOKEN 环境变量")

client = SmartHomeClient(
    base_url=base_url,
    access_token=access_token,
)

devices = client.devices.list(page=1, page_size=20)
print("设备数量", devices["total"])

control_device_id = os.getenv("SMART_HOME_CONTROL_DEVICE_ID")
if control_device_id:
    result = client.devices.control(int(control_device_id), "turn_on")
    print("设备控制结果", result.get("result_message", result))
