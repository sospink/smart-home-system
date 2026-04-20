package model

import "time"

// DeviceModelDefinition 描述设备模型的属性、功能点与事件定义。
type DeviceModelDefinition struct {
	ID                     uint      `gorm:"primaryKey" json:"id"`
	TenantCode             string    `gorm:"size:64;index;uniqueIndex:uk_device_model_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Name                   string    `gorm:"size:128;not null" json:"name"`
	ModelCode              string    `gorm:"size:64;uniqueIndex:uk_device_model_tenant_code,priority:2;not null" json:"model_code"`
	Category               string    `gorm:"size:64;not null" json:"category"`
	ProtocolType           string    `gorm:"size:32;index" json:"protocol_type"`
	SourceType             string    `gorm:"size:64;index" json:"source_type"`
	PropertyCodes          string    `gorm:"type:text" json:"property_codes"`
	FunctionCodes          string    `gorm:"type:text" json:"function_codes"`
	EventCodes             string    `gorm:"type:text" json:"event_codes"`
	PropertyMappingSummary string    `gorm:"size:255" json:"property_mapping_summary"`
	Description            string    `gorm:"size:255" json:"description"`
	BoundDeviceCount       int       `gorm:"not null;default:0" json:"bound_device_count"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}
