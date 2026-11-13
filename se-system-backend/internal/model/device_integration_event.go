package model

import "time"

// DeviceIntegrationEvent 描述设备接入、同步与控制过程中的关键事件。
type DeviceIntegrationEvent struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	TenantCode       string    `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	GatewayCode      string    `gorm:"size:64;index;not null" json:"gateway_code"`
	DriverCode       string    `gorm:"size:64;index;not null" json:"driver_code"`
	ProtocolType     string    `gorm:"size:32;index;not null" json:"protocol_type"`
	EventType        string    `gorm:"size:32;index;not null" json:"event_type"`
	Status           string    `gorm:"size:32;index;not null" json:"status"`
	DeviceID         *uint     `gorm:"index" json:"device_id"`
	DeviceProductKey string    `gorm:"size:128;index" json:"device_product_key"`
	Message          string    `gorm:"size:255" json:"message"`
	Detail           string    `gorm:"type:text" json:"detail"`
	CreatedAt        time.Time `json:"created_at"`
}
