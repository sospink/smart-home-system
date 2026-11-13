package model

import "time"

const (
	DeviceSourceKindReal   = "real"
	DeviceSourceKindSample = "sample"
)

// Device 描述设备基础信息，供设备列表与详情页使用。
type Device struct {
	ID               uint       `gorm:"primaryKey;index:idx_devices_tenant_source_id,priority:3" json:"id"`
	Name             string     `gorm:"size:128;not null" json:"name"`
	ProductKey       string     `gorm:"size:64;uniqueIndex;not null" json:"product_key"`
	Category         string     `gorm:"size:64;not null" json:"category"`
	ModelCode        string     `gorm:"size:64;index" json:"model_code"`
	TenantCode       string     `gorm:"size:64;index;index:idx_devices_tenant_source_id,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	GroupName        string     `gorm:"size:64" json:"group_name"`
	Tags             string     `gorm:"size:255" json:"tags"`
	Status           string     `gorm:"size:32;not null;default:offline" json:"status"`
	AlarmInfo        string     `gorm:"size:255" json:"alarm_info"`
	GatewayCode      string     `gorm:"size:64;index" json:"gateway_code"`
	ProtocolType     string     `gorm:"size:32;index" json:"protocol_type"`
	SourceType       string     `gorm:"size:64;index" json:"source_type"`
	SourceKind       string     `gorm:"size:16;index;index:idx_devices_tenant_source_id,priority:2;not null;default:sample" json:"source_kind"`
	ExternalDeviceID string     `gorm:"size:128;index" json:"external_device_id"`
	Description      string     `gorm:"size:255" json:"description"`
	ControlSupported bool       `gorm:"-" json:"control_supported"`
	ControlAvailable bool       `gorm:"-" json:"control_available"`
	LastSyncAt       *time.Time `json:"last_sync_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// IsRealSource 判断设备是否来自已经完成现场接入的真实驱动。
func (d Device) IsRealSource() bool {
	return d.SourceKind == DeviceSourceKindReal
}
