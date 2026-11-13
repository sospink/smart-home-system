package integration

import (
	"context"
	"strings"
	"testing"
)

// TestPlatformAdaptersRejectExecutionWithoutFieldDrivers 验证预留协议不会生成模拟设备、固定控制结果或固定遥测。
func TestPlatformAdaptersRejectExecutionWithoutFieldDrivers(t *testing.T) {
	registry := NewRegistry()
	adapterCodes := []string{"mqtt-core", "zigbee-bridge", "wifi-hub", "ble-nearby", "modbus-edge", "vendor-private"}
	gateway := GatewayConfig{GatewayCode: "gateway-room-a-main", Host: "127.0.0.1", Port: 1883}
	device := DeviceBinding{DeviceID: 1, Name: "平台样例设备", ExternalDeviceID: "sample-device"}

	for _, adapterCode := range adapterCodes {
		t.Run(adapterCode, func(t *testing.T) {
			adapter, ok := registry.GetByCode(adapterCode)
			if !ok {
				t.Fatalf("GetByCode(%q) 未找到预留协议驱动", adapterCode)
			}

			health, err := adapter.Health(context.Background(), gateway)
			if err != nil {
				t.Fatalf("Health(%q) error = %v, want nil", adapterCode, err)
			}
			if health.Status == "ready" || !strings.Contains(health.LastError, "未接入现场执行器") {
				t.Errorf("Health(%q) = %#v, want non-ready field diagnosis", adapterCode, health)
			}

			devices, err := adapter.DiscoverDevices(context.Background(), gateway)
			if err == nil || len(devices) != 0 {
				t.Errorf("DiscoverDevices(%q) = %#v, %v, want empty result and error", adapterCode, devices, err)
			}

			snapshot, err := adapter.SyncDeviceState(context.Background(), gateway, device)
			if err == nil || snapshot != nil {
				t.Errorf("SyncDeviceState(%q) = %#v, %v, want nil and error", adapterCode, snapshot, err)
			}

			result, err := adapter.SendCommand(context.Background(), gateway, device, CommandRequest{Command: "turn_on"})
			if err == nil || result != nil {
				t.Errorf("SendCommand(%q) = %#v, %v, want nil and error", adapterCode, result, err)
			}

			telemetries, err := adapter.PullTelemetry(context.Background(), gateway, device)
			if err == nil || len(telemetries) != 0 {
				t.Errorf("PullTelemetry(%q) = %#v, %v, want empty result and error", adapterCode, telemetries, err)
			}
		})
	}
}
