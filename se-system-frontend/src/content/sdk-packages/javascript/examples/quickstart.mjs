import { SmartHomeClient } from "../src/index.js";

const baseURL = process.env.SMART_HOME_BASE_URL || "http://localhost:8081/api/v1";
const accessToken = process.env.SMART_HOME_ACCESS_TOKEN;

if (!accessToken) {
  throw new Error("请先设置 SMART_HOME_ACCESS_TOKEN 环境变量");
}

const client = new SmartHomeClient({
  baseURL,
  accessToken,
});

const devices = await client.devices.list({ page: 1, pageSize: 20 });
console.log("设备数量", devices.total);

const controlDeviceId = process.env.SMART_HOME_CONTROL_DEVICE_ID;
if (controlDeviceId) {
  const result = await client.devices.control(Number(controlDeviceId), "turn_on");
  console.log("设备控制结果", result.result_message || result);
}
