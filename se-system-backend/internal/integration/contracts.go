package integration

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ProtocolType 描述平台内部统一识别的协议类型。
type ProtocolType string

const (
	ProtocolMQTT         ProtocolType = "mqtt"
	ProtocolZigbee       ProtocolType = "zigbee"
	ProtocolWiFi         ProtocolType = "wifi"
	ProtocolBLE          ProtocolType = "ble"
	ProtocolModbus       ProtocolType = "modbus"
	ProtocolVendorCustom ProtocolType = "vendor_private"
)

// Capability 描述协议驱动当前支持的能力标签。
type Capability string

const (
	CapabilityDiscover  Capability = "discover"
	CapabilityControl   Capability = "control"
	CapabilityTelemetry Capability = "telemetry"
)

// GatewayConfig 描述协议驱动运行时需要读取的网关配置。
type GatewayConfig struct {
	GatewayCode string
	Name        string
	Status      string
	Host        string
	Port        int
	ConfigJSON  string
}

// DeviceBinding 描述协议驱动执行同步和控制时所需的设备绑定信息。
type DeviceBinding struct {
	DeviceID          uint
	Name              string
	ProductKey        string
	ExternalDeviceID  string
	Category          string
	GroupName         string
	ProtocolType      ProtocolType
	SourceType        string
	CurrentStatus     string
	ModelCode         string
	PropertyMapHint   string
	LastSyncAt        *time.Time
}

// ProtocolDriverMeta 描述驱动元信息，供网关页和后续接入注册中心展示。
type ProtocolDriverMeta struct {
	Code         string
	Name         string
	ProtocolType ProtocolType
	Version      string
	DefaultPort  int
	Capabilities []Capability
	Description  string
}

// GatewayRuntimeStatus 描述驱动当前运行状态、最近心跳与错误信息。
type GatewayRuntimeStatus struct {
	GatewayCode      string
	DriverCode       string
	Status           string
	LastHeartbeatAt  time.Time
	LastError        string
	ConfigDigest     string
	ConnectedDevices int
}

// DiscoveredDevice 描述通过驱动发现到的平台统一设备对象。
type DiscoveredDevice struct {
	ExternalDeviceID string
	Name             string
	ProductKey       string
	Category         string
	GroupName        string
	ProtocolType     ProtocolType
	SourceType       string
	ModelCode        string
	Tags             []string
	Description      string
	Status           string
}

// DeviceStateSnapshot 描述驱动同步回来的设备状态快照。
type DeviceStateSnapshot struct {
	ExternalDeviceID string
	Status           string
	ReportedAt       time.Time
	SignalLevel      int
	LastAction       string
}

// TelemetryEnvelope 描述统一遥测数据包，后续可直接落入时序数据表。
type TelemetryEnvelope struct {
	ExternalDeviceID string
	MetricCode       string
	MetricLabel      string
	Value            float64
	Unit             string
	SourceType       string
	ReportedAt       time.Time
	Payload          map[string]any
}

// CommandRequest 描述统一设备控制请求。
type CommandRequest struct {
	DeviceID         uint
	ExternalDeviceID string
	Command          string
	Payload          map[string]any
	RequestedAt      time.Time
}

// CommandResult 描述设备控制统一返回结果。
type CommandResult struct {
	Success    bool
	NextStatus string
	Message    string
	ExecutedAt time.Time
}

// Adapter 定义协议适配器的最小能力集合，未来真实硬件接入时只需补实现即可。
type Adapter interface {
	Meta() ProtocolDriverMeta
	DiscoverDevices(context.Context, GatewayConfig) ([]DiscoveredDevice, error)
	SyncDeviceState(context.Context, GatewayConfig, DeviceBinding) (*DeviceStateSnapshot, error)
	SendCommand(context.Context, GatewayConfig, DeviceBinding, CommandRequest) (*CommandResult, error)
	PullTelemetry(context.Context, GatewayConfig, DeviceBinding) ([]TelemetryEnvelope, error)
	Health(context.Context, GatewayConfig) (*GatewayRuntimeStatus, error)
}

// Registry 负责维护当前可用的协议驱动注册表。
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
}

// NewRegistry 负责创建驱动注册表，并注册默认的演示适配器。
func NewRegistry() *Registry {
	registry := &Registry{
		adapters: make(map[string]Adapter),
	}

	defaultAdapters := []Adapter{
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "mqtt-core",
				Name:         "MQTT 统一接入驱动",
				ProtocolType: ProtocolMQTT,
				Version:      "v0.1-mock",
				DefaultPort:  1883,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl, CapabilityTelemetry},
				Description:  "用于状态上报、控制指令下发和设备发现的统一 MQTT 接入驱动。",
			},
			"ready",
		),
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "zigbee-bridge",
				Name:         "Zigbee 桥接驱动",
				ProtocolType: ProtocolZigbee,
				Version:      "v0.1-mock",
				DefaultPort:  8081,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "用于门磁、开关、人体传感器等 Zigbee 设备的桥接演示驱动。",
			},
			"ready",
		),
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "wifi-hub",
				Name:         "WiFi 设备驱动",
				ProtocolType: ProtocolWiFi,
				Version:      "v0.1-mock",
				DefaultPort:  8883,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl, CapabilityTelemetry},
				Description:  "用于摄像头、空调、新风等 WiFi 设备的统一接入演示驱动。",
			},
			"ready",
		),
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "ble-nearby",
				Name:         "BLE 近场驱动",
				ProtocolType: ProtocolBLE,
				Version:      "v0.1-mock",
				DefaultPort:  5683,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "用于门锁、近场信标与蓝牙低功耗设备的接入演示驱动。",
			},
			"standby",
		),
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "modbus-edge",
				Name:         "Modbus 边缘驱动",
				ProtocolType: ProtocolModbus,
				Version:      "v0.1-mock",
				DefaultPort:  502,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "用于能耗仪表和工业边缘采集模块的演示驱动。",
			},
			"standby",
		),
		newMockAdapter(
			ProtocolDriverMeta{
				Code:         "vendor-private",
				Name:         "厂商私有协议驱动",
				ProtocolType: ProtocolVendorCustom,
				Version:      "v0.1-mock",
				DefaultPort:  9002,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl},
				Description:  "用于后续线下联调时接入厂商私有协议的预留驱动。",
			},
			"offline",
		),
	}

	for _, adapter := range defaultAdapters {
		_ = registry.Register(adapter)
	}

	return registry
}

// Register 负责注册单个协议适配器。
func (r *Registry) Register(adapter Adapter) error {
	if adapter == nil {
		return fmt.Errorf("协议适配器不能为空")
	}

	meta := adapter.Meta()
	if strings.TrimSpace(meta.Code) == "" {
		return fmt.Errorf("协议适配器编码不能为空")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters[meta.Code] = adapter
	return nil
}

// List 负责按稳定顺序返回当前已注册的驱动列表。
func (r *Registry) List() []Adapter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order := []string{
		"mqtt-core",
		"zigbee-bridge",
		"wifi-hub",
		"ble-nearby",
		"modbus-edge",
		"vendor-private",
	}

	result := make([]Adapter, 0, len(r.adapters))
	seen := make(map[string]struct{}, len(order))
	for _, code := range order {
		if adapter, ok := r.adapters[code]; ok {
			result = append(result, adapter)
			seen[code] = struct{}{}
		}
	}

	for code, adapter := range r.adapters {
		if _, ok := seen[code]; ok {
			continue
		}
		result = append(result, adapter)
	}

	return result
}

// GetByCode 负责按驱动编码查找适配器。
func (r *Registry) GetByCode(code string) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	adapter, ok := r.adapters[strings.TrimSpace(code)]
	return adapter, ok
}

// GetByProtocol 负责按协议类型查找适配器。
func (r *Registry) GetByProtocol(protocolType ProtocolType) (Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, adapter := range r.adapters {
		if adapter.Meta().ProtocolType == protocolType {
			return adapter, true
		}
	}

	return nil, false
}

type mockAdapter struct {
	meta   ProtocolDriverMeta
	status string
}

func newMockAdapter(meta ProtocolDriverMeta, status string) Adapter {
	return &mockAdapter{
		meta:   meta,
		status: status,
	}
}

// Meta 负责返回驱动元信息。
func (a *mockAdapter) Meta() ProtocolDriverMeta {
	return a.meta
}

// DiscoverDevices 负责返回演示设备发现结果，便于在未知硬件前先打通接入边界。
func (a *mockAdapter) DiscoverDevices(_ context.Context, gateway GatewayConfig) ([]DiscoveredDevice, error) {
	deviceKeyPrefix := strings.ReplaceAll(string(a.meta.ProtocolType), "_", "-")
	modelCode := fmt.Sprintf("%s-model", deviceKeyPrefix)

	return []DiscoveredDevice{
		{
			ExternalDeviceID: fmt.Sprintf("%s-%s-node-01", gateway.GatewayCode, deviceKeyPrefix),
			Name:             fmt.Sprintf("%s 演示设备", a.meta.Name),
			ProductKey:       fmt.Sprintf("%s-%s-demo", deviceKeyPrefix, gateway.GatewayCode),
			Category:         mockCategoryByProtocol(a.meta.ProtocolType),
			GroupName:        "自动发现",
			ProtocolType:     a.meta.ProtocolType,
			SourceType:       fmt.Sprintf("%s_adapter", a.meta.Code),
			ModelCode:        modelCode,
			Tags:             []string{"自动发现", string(a.meta.ProtocolType)},
			Description:      fmt.Sprintf("通过 %s 自动发现的演示设备。", a.meta.Name),
			Status:           mockStatusByRuntime(a.status),
		},
	}, nil
}

// SyncDeviceState 负责模拟协议驱动的状态回写行为。
func (a *mockAdapter) SyncDeviceState(_ context.Context, _ GatewayConfig, device DeviceBinding) (*DeviceStateSnapshot, error) {
	status := device.CurrentStatus
	if status == "" {
		status = mockStatusByRuntime(a.status)
	}

	return &DeviceStateSnapshot{
		ExternalDeviceID: device.ExternalDeviceID,
		Status:           status,
		ReportedAt:       time.Now(),
		SignalLevel:      68,
		LastAction:       "状态同步",
	}, nil
}

// SendCommand 负责模拟控制命令执行结果。
func (a *mockAdapter) SendCommand(_ context.Context, _ GatewayConfig, device DeviceBinding, request CommandRequest) (*CommandResult, error) {
	nextStatus := device.CurrentStatus
	switch request.Command {
	case "turn_on", "enable":
		nextStatus = "online"
	case "turn_off":
		nextStatus = "offline"
	case "disable":
		nextStatus = "disabled"
	case "reboot":
		if nextStatus == "" {
			nextStatus = "online"
		}
	}

	return &CommandResult{
		Success:    true,
		NextStatus: nextStatus,
		Message:    fmt.Sprintf("%s 已通过 %s 执行 %s", device.Name, a.meta.Name, request.Command),
		ExecutedAt: time.Now(),
	}, nil
}

// PullTelemetry 负责模拟读取遥测数据，用于后续统一落库。
func (a *mockAdapter) PullTelemetry(_ context.Context, _ GatewayConfig, device DeviceBinding) ([]TelemetryEnvelope, error) {
	now := time.Now()
	return []TelemetryEnvelope{
		{
			ExternalDeviceID: device.ExternalDeviceID,
			MetricCode:       "temperature",
			MetricLabel:      "环境温度",
			Value:            24.6,
			Unit:             "°C",
			SourceType:       device.SourceType,
			ReportedAt:       now,
			Payload: map[string]any{
				"driver":   a.meta.Code,
				"protocol": string(a.meta.ProtocolType),
			},
		},
		{
			ExternalDeviceID: device.ExternalDeviceID,
			MetricCode:       "humidity",
			MetricLabel:      "环境湿度",
			Value:            48.2,
			Unit:             "%",
			SourceType:       device.SourceType,
			ReportedAt:       now,
			Payload: map[string]any{
				"driver":   a.meta.Code,
				"protocol": string(a.meta.ProtocolType),
			},
		},
	}, nil
}

// Health 负责返回当前驱动运行态，用于网关页展示。
func (a *mockAdapter) Health(_ context.Context, gateway GatewayConfig) (*GatewayRuntimeStatus, error) {
	return &GatewayRuntimeStatus{
		GatewayCode:     gateway.GatewayCode,
		DriverCode:      a.meta.Code,
		Status:          a.status,
		LastHeartbeatAt: time.Now(),
		ConfigDigest:    fmt.Sprintf("%s:%d", gateway.Host, gateway.Port),
	}, nil
}

func mockCategoryByProtocol(protocolType ProtocolType) string {
	switch protocolType {
	case ProtocolZigbee:
		return "light"
	case ProtocolWiFi:
		return "air_conditioner"
	case ProtocolBLE:
		return "access_control"
	case ProtocolModbus:
		return "security"
	default:
		return "light"
	}
}

func mockStatusByRuntime(status string) string {
	switch status {
	case "offline":
		return "offline"
	case "standby":
		return "offline"
	default:
		return "online"
	}
}
