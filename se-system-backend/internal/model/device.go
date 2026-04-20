package model

import "time"

// Device 描述设备基础信息，供设备列表与详情页使用。
type Device struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	Name             string     `gorm:"size:128;not null" json:"name"`
	ProductKey       string     `gorm:"size:64;uniqueIndex;not null" json:"product_key"`
	Category         string     `gorm:"size:64;not null" json:"category"`
	TenantCode       string     `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	GroupName        string     `gorm:"size:64" json:"group_name"`
	Tags             string     `gorm:"size:255" json:"tags"`
	Status           string     `gorm:"size:32;not null;default:offline" json:"status"`
	GatewayCode      string     `gorm:"size:64;index" json:"gateway_code"`
	ProtocolType     string     `gorm:"size:32;index" json:"protocol_type"`
	SourceType       string     `gorm:"size:64;index" json:"source_type"`
	ExternalDeviceID string     `gorm:"size:128;index" json:"external_device_id"`
	Description      string     `gorm:"size:255" json:"description"`
	LastSyncAt       *time.Time `json:"last_sync_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
