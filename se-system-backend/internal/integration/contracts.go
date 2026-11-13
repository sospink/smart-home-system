package integration

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ProtocolType 描述平台内部统一识别的协议类型。
type ProtocolType string

const (
	ProtocolMQTT          ProtocolType = "mqtt"
	ProtocolZigbee        ProtocolType = "zigbee"
	ProtocolWiFi          ProtocolType = "wifi"
	ProtocolBLE           ProtocolType = "ble"
	ProtocolModbus        ProtocolType = "modbus"
	ProtocolHomeAssistant ProtocolType = "home_assistant"
	ProtocolVendorCustom  ProtocolType = "vendor_private"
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
	TenantCode  string
	GatewayCode string
	Name        string
	Status      string
	Host        string
	Port        int
	DriverType  string
	ConfigJSON  string
}

// DeviceBinding 描述协议驱动执行同步和控制时所需的设备绑定信息。
type DeviceBinding struct {
	DeviceID         uint
	Name             string
	ProductKey       string
	ExternalDeviceID string
	Category         string
	GroupName        string
	ProtocolType     ProtocolType
	SourceType       string
	CurrentStatus    string
	ModelCode        string
	PropertyMapHint  string
	LastSyncAt       *time.Time
}

// ProtocolDriverMeta 描述驱动元信息，供网关页和后续接入注册中心展示。
type ProtocolDriverMeta struct {
	Code             string
	Name             string
	ProtocolType     ProtocolType
	Version          string
	DefaultPort      int
	Capabilities     []Capability
	FieldAccessReady bool
	ExecutionReady   bool
	Description      string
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
	SignalLevel      *int
	LastAction       string
}

// TelemetryEnvelope 描述统一遥测数据包，后续可直接落入时序数据表。
type TelemetryEnvelope struct {
	ExternalDeviceID string
	MetricCode       string
	MetricLabel      string
	Value            float64
	TextValue        string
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

// RealtimeStateReader 描述支持批量只读状态回读的协议驱动能力。
// 实时监控只读取当前状态，不执行设备发现、控制或遥测历史写入。
type RealtimeStateReader interface {
	ReadRealtimeStates(context.Context, GatewayConfig, []DeviceBinding) ([]DeviceStateSnapshot, error)
}

// Registry 负责维护当前可用的协议驱动注册表。
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]Adapter
}

// RegistryOption 描述驱动注册表的可选初始化参数。
type RegistryOption func(*registryOptions)

type registryOptions struct {
	homeAssistantToken               string
	homeAssistantRequestTimeout      time.Duration
	homeAssistantConfirmationTimeout time.Duration
	homeAssistantHTTPClient          *http.Client
}

// WithHomeAssistantConfig 负责注入 Home Assistant 后端凭据与超时配置。
func WithHomeAssistantConfig(token string, requestTimeout time.Duration, confirmationTimeout time.Duration) RegistryOption {
	return func(options *registryOptions) {
		options.homeAssistantToken = strings.TrimSpace(token)
		options.homeAssistantRequestTimeout = requestTimeout
		options.homeAssistantConfirmationTimeout = confirmationTimeout
	}
}

// withHomeAssistantHTTPClient 仅供集成测试注入受控 HTTP 客户端。
func withHomeAssistantHTTPClient(client *http.Client) RegistryOption {
	return func(options *registryOptions) {
		options.homeAssistantHTTPClient = client
	}
}

// NewRegistry 负责创建驱动注册表，并注册平台侧协议契约与 Home Assistant 真实适配器。
func NewRegistry(options ...RegistryOption) *Registry {
	registryOptions := registryOptions{
		homeAssistantRequestTimeout:      5 * time.Second,
		homeAssistantConfirmationTimeout: 10 * time.Second,
	}
	for _, option := range options {
		option(&registryOptions)
	}

	registry := &Registry{
		adapters: make(map[string]Adapter),
	}

	defaultAdapters := []Adapter{
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "mqtt-core",
				Name:         "MQTT 统一接入驱动",
				ProtocolType: ProtocolMQTT,
				Version:      "v1.0-platform",
				DefaultPort:  1883,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl, CapabilityTelemetry},
				Description:  "MQTT 接入接口已预留，需接入现场执行器后才能发现、控制和采集设备。",
			},
			"standby",
		),
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "zigbee-bridge",
				Name:         "Zigbee 桥接驱动",
				ProtocolType: ProtocolZigbee,
				Version:      "v1.0-platform",
				DefaultPort:  8081,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "Zigbee 桥接接口已预留，需接入 Zigbee2MQTT 与现场设备后联调。",
			},
			"standby",
		),
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "wifi-hub",
				Name:         "WiFi 设备驱动",
				ProtocolType: ProtocolWiFi,
				Version:      "v1.0-platform",
				DefaultPort:  8883,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl, CapabilityTelemetry},
				Description:  "WiFi 设备接入接口已预留，需接入厂商执行器与现场设备后联调。",
			},
			"standby",
		),
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "ble-nearby",
				Name:         "BLE蓝牙协议近场驱动",
				ProtocolType: ProtocolBLE,
				Version:      "v1.0-platform",
				DefaultPort:  5683,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "BLE 接入接口已预留，需接入现场蓝牙网关与设备后联调。",
			},
			"standby",
		),
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "modbus-edge",
				Name:         "Modbus 边缘驱动",
				ProtocolType: ProtocolModbus,
				Version:      "v1.0-platform",
				DefaultPort:  502,
				Capabilities: []Capability{CapabilityDiscover, CapabilityTelemetry},
				Description:  "Modbus 接入接口已预留，需接入现场边缘网关与仪表后联调。",
			},
			"standby",
		),
		newPlatformAdapter(
			ProtocolDriverMeta{
				Code:         "vendor-private",
				Name:         "厂商私有协议驱动",
				ProtocolType: ProtocolVendorCustom,
				Version:      "v1.0-platform",
				DefaultPort:  9002,
				Capabilities: []Capability{CapabilityDiscover, CapabilityControl},
				Description:  "用于后续线下联调时接入厂商私有协议的预留驱动。",
			},
			"offline",
		),
		newHomeAssistantAdapter(homeAssistantAdapterOptions{
			token:               registryOptions.homeAssistantToken,
			requestTimeout:      registryOptions.homeAssistantRequestTimeout,
			confirmationTimeout: registryOptions.homeAssistantConfirmationTimeout,
			httpClient:          registryOptions.homeAssistantHTTPClient,
		}),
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
		"home-assistant",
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

type platformAdapter struct {
	meta   ProtocolDriverMeta
	status string
}

func newPlatformAdapter(meta ProtocolDriverMeta, status string) Adapter {
	return &platformAdapter{
		meta:   meta,
		status: status,
	}
}

// Meta 负责返回驱动元信息。
func (a *platformAdapter) Meta() ProtocolDriverMeta {
	return a.meta
}

// DiscoverDevices 在未接入现场执行器时明确拒绝发现，避免生成虚构设备。
func (a *platformAdapter) DiscoverDevices(_ context.Context, _ GatewayConfig) ([]DiscoveredDevice, error) {
	return nil, a.unsupportedOperationError("设备发现")
}

// SyncDeviceState 在未接入现场执行器时拒绝状态同步，避免伪造设备回执。
func (a *platformAdapter) SyncDeviceState(_ context.Context, _ GatewayConfig, _ DeviceBinding) (*DeviceStateSnapshot, error) {
	return nil, a.unsupportedOperationError("状态同步")
}

// SendCommand 在未接入现场执行器时拒绝控制，禁止返回固定成功结果。
func (a *platformAdapter) SendCommand(_ context.Context, _ GatewayConfig, _ DeviceBinding, _ CommandRequest) (*CommandResult, error) {
	return nil, a.unsupportedOperationError("设备控制")
}

// PullTelemetry 在未接入现场执行器时拒绝采集，禁止写入固定遥测数据。
func (a *platformAdapter) PullTelemetry(_ context.Context, _ GatewayConfig, _ DeviceBinding) ([]TelemetryEnvelope, error) {
	return nil, a.unsupportedOperationError("遥测采集")
}

// Health 负责返回预留驱动的待联调状态，不把接口定义误报为现场就绪。
func (a *platformAdapter) Health(_ context.Context, gateway GatewayConfig) (*GatewayRuntimeStatus, error) {
	return &GatewayRuntimeStatus{
		GatewayCode:  gateway.GatewayCode,
		DriverCode:   a.meta.Code,
		Status:       a.status,
		LastError:    "当前未接入现场执行器，待现场联调",
		ConfigDigest: fmt.Sprintf("%s:%d", gateway.Host, gateway.Port),
	}, nil
}

// unsupportedOperationError 统一返回预留协议尚不可执行的中文诊断。
func (a *platformAdapter) unsupportedOperationError(operation string) error {
	return fmt.Errorf("%s仅完成平台接口预留，尚未接入现场执行器，无法执行%s", a.meta.Name, operation)
}
