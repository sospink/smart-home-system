package model

import "time"

// DeviceGateway 描述设备统一接入网关的基础配置与运行状态。
type DeviceGateway struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TenantCode      string    `gorm:"size:64;index;uniqueIndex:uk_device_gateway_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Name            string    `gorm:"size:128;not null" json:"name"`
	GatewayCode     string    `gorm:"size:64;uniqueIndex:uk_device_gateway_tenant_code,priority:2;not null" json:"gateway_code"`
	Status          string    `gorm:"size:32;not null;default:active" json:"status"`
	Host            string    `gorm:"size:128;not null" json:"host"`
	Port            int       `gorm:"not null;default:1883" json:"port"`
	ProtocolSummary string    `gorm:"size:255" json:"protocol_summary"`
	DriverType      string    `gorm:"size:64" json:"driver_type"`
	DriverVersion   string    `gorm:"size:64" json:"driver_version"`
	Capabilities    string    `gorm:"size:255" json:"capabilities"`
	LastError       string    `gorm:"size:255" json:"last_error"`
	ConfigJSON      string    `gorm:"type:text" json:"config_json"`
	Description     string    `gorm:"size:255" json:"description"`
	LastHeartbeatAt time.Time `json:"last_heartbeat_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
