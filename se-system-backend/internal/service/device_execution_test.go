package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

const (
	testControlDriverCode   = "test-control-driver"
	testControlGatewayCode  = "test-control-gateway"
	testControlProtocolType = integration.ProtocolType("test_control")
)

type testControlAdapter struct{}

func (a *testControlAdapter) Meta() integration.ProtocolDriverMeta {
	return integration.ProtocolDriverMeta{
		Code:             testControlDriverCode,
		Name:             "测试控制执行器",
		ProtocolType:     testControlProtocolType,
		Version:          "test-only",
		Capabilities:     []integration.Capability{integration.CapabilityControl},
		FieldAccessReady: true,
		ExecutionReady:   true,
	}
}

func (a *testControlAdapter) DiscoverDevices(context.Context, integration.GatewayConfig) ([]integration.DiscoveredDevice, error) {
	return nil, fmt.Errorf("测试控制执行器不支持设备发现")
}

func (a *testControlAdapter) SyncDeviceState(context.Context, integration.GatewayConfig, integration.DeviceBinding) (*integration.DeviceStateSnapshot, error) {
	return nil, fmt.Errorf("测试控制执行器不支持状态同步")
}

func (a *testControlAdapter) SendCommand(
	_ context.Context,
	_ integration.GatewayConfig,
	device integration.DeviceBinding,
	request integration.CommandRequest,
) (*integration.CommandResult, error) {
	nextStatus := device.CurrentStatus
	switch request.Command {
	case "turn_on":
		nextStatus = "online"
	case "turn_off":
		nextStatus = "offline"
	default:
		return nil, fmt.Errorf("测试控制执行器不支持指令 %s", request.Command)
	}
	return &integration.CommandResult{
		Success:    true,
		NextStatus: nextStatus,
		Message:    fmt.Sprintf("测试执行器已确认设备%s", map[bool]string{true: "开启", false: "关闭"}[nextStatus == "online"]),
		ExecutedAt: time.Now(),
	}, nil
}

func (a *testControlAdapter) PullTelemetry(context.Context, integration.GatewayConfig, integration.DeviceBinding) ([]integration.TelemetryEnvelope, error) {
	return nil, fmt.Errorf("测试控制执行器不支持遥测采集")
}

func (a *testControlAdapter) Health(_ context.Context, gateway integration.GatewayConfig) (*integration.GatewayRuntimeStatus, error) {
	return &integration.GatewayRuntimeStatus{
		GatewayCode:      gateway.GatewayCode,
		DriverCode:       testControlDriverCode,
		Status:           "ready",
		LastHeartbeatAt:  time.Now(),
		ConnectedDevices: 1,
	}, nil
}

// newTestControlledDeviceService 创建仅供单元测试使用的受控回执执行链路。
func newTestControlledDeviceService(t *testing.T, db *gorm.DB) *DeviceService {
	t.Helper()
	if err := db.AutoMigrate(&model.DeviceGateway{}, &model.DeviceIntegrationEvent{}); err != nil {
		t.Fatalf("AutoMigrate(test control gateway) error = %v, want nil", err)
	}
	gateway := model.DeviceGateway{
		TenantCode:  defaultTenantCode,
		Name:        "测试控制网关",
		GatewayCode: testControlGatewayCode,
		Status:      "active",
		Host:        "127.0.0.1",
		Port:        1,
		DriverType:  testControlDriverCode,
	}
	if err := db.Where("tenant_code = ? AND gateway_code = ?", gateway.TenantCode, gateway.GatewayCode).
		FirstOrCreate(&gateway).Error; err != nil {
		t.Fatalf("FirstOrCreate(test control gateway) error = %v, want nil", err)
	}

	registry := integration.NewRegistry()
	if err := registry.Register(&testControlAdapter{}); err != nil {
		t.Fatalf("Register(test control adapter) error = %v, want nil", err)
	}
	gatewayService := NewDeviceGatewayService(db, nil, registry)
	deviceService := NewDeviceService(db, nil, gatewayService)
	gatewayService.SetDeviceService(deviceService)
	return deviceService
}

// markTestControlledDevice 为测试设备挂接受控协议执行器。
func markTestControlledDevice(device *model.Device) {
	device.GatewayCode = testControlGatewayCode
	device.ProtocolType = string(testControlProtocolType)
	device.SourceType = "test-control-executor"
	device.SourceKind = model.DeviceSourceKindReal
	device.ExternalDeviceID = device.ProductKey
}

func TestDeviceListExposesRealDriverControlAvailability(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	deviceService := newTestControlledDeviceService(t, db)
	controlledDevice := model.Device{
		TenantCode: defaultTenantCode,
		Name:       "受控执行设备",
		ProductKey: "controlled-device",
		Category:   "light",
		Status:     "offline",
	}
	markTestControlledDevice(&controlledDevice)
	sampleDevice := model.Device{
		TenantCode:       defaultTenantCode,
		Name:             "平台样例设备",
		ProductKey:       "sample-device",
		Category:         "light",
		Status:           "online",
		GatewayCode:      testControlGatewayCode,
		ProtocolType:     string(integration.ProtocolMQTT),
		SourceType:       "mqtt_core",
		ExternalDeviceID: "sample-device-entity",
	}
	if err := db.Create(&[]model.Device{controlledDevice, sampleDevice}).Error; err != nil {
		t.Fatalf("Create(control availability devices) error = %v, want nil", err)
	}

	result, err := deviceService.ListDevices(ctx, DeviceListQuery{Page: 1, PageSize: 20, SourceScope: "all"})
	if err != nil {
		t.Fatalf("ListDevices(control availability) error = %v, want nil", err)
	}
	availability := make(map[string]bool, len(result.Items))
	support := make(map[string]bool, len(result.Items))
	for _, device := range result.Items {
		availability[device.ProductKey] = device.ControlAvailable
		support[device.ProductKey] = device.ControlSupported
	}
	if !availability[controlledDevice.ProductKey] || !support[controlledDevice.ProductKey] {
		t.Errorf("controlled device availability/support = %v/%v, want true/true", availability[controlledDevice.ProductKey], support[controlledDevice.ProductKey])
	}
	if availability[sampleDevice.ProductKey] || support[sampleDevice.ProductKey] {
		t.Errorf("sample device availability/support = %v/%v, want false/false", availability[sampleDevice.ProductKey], support[sampleDevice.ProductKey])
	}
}

func TestDeviceListSeparatesRealNonHomeAssistantSourceFromSampleRecords(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	deviceService := newTestControlledDeviceService(t, db)
	realDevice := model.Device{TenantCode: defaultTenantCode, Name: "真实 MQTT 灯", ProductKey: "real-mqtt-light", Category: "light", Status: "online"}
	markTestControlledDevice(&realDevice)
	sampleDevice := model.Device{
		TenantCode: defaultTenantCode, Name: "平台 HA 样例", ProductKey: "sample-ha-record", Category: "light", Status: "online",
		SourceType: "home-assistant", SourceKind: model.DeviceSourceKindSample,
	}
	if err := db.Create(&[]model.Device{realDevice, sampleDevice}).Error; err != nil {
		t.Fatalf("Create(source boundary devices) error = %v, want nil", err)
	}

	realResult, err := deviceService.ListDevices(ctx, DeviceListQuery{Page: 1, PageSize: 20, SourceScope: "real"})
	if err != nil {
		t.Fatalf("ListDevices(real) error = %v, want nil", err)
	}
	if realResult.Total != 1 || realResult.Items[0].ProductKey != realDevice.ProductKey {
		t.Fatalf("ListDevices(real) = %+v, want only non-HA real device", realResult.Items)
	}
	sampleResult, err := deviceService.ListDevices(ctx, DeviceListQuery{Page: 1, PageSize: 20, SourceScope: "sample"})
	if err != nil {
		t.Fatalf("ListDevices(sample) error = %v, want nil", err)
	}
	if sampleResult.Total != 1 || sampleResult.Items[0].ProductKey != sampleDevice.ProductKey {
		t.Fatalf("ListDevices(sample) = %+v, want HA sample record", sampleResult.Items)
	}
}
