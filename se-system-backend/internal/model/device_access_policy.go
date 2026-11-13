package model

import "time"

// DeviceAccessPolicy 描述设备访问权限控制页使用的授权矩阵记录。
type DeviceAccessPolicy struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TenantCode  string    `gorm:"size:64;index;index:idx_device_access_subject,priority:1;not null" json:"tenant_code"`
	TenantName  string    `gorm:"size:128;not null" json:"tenant_name"`
	TargetType  string    `gorm:"size:32;index;index:idx_device_access_subject,priority:2;not null" json:"target_type"`
	TargetID    uint      `gorm:"index;index:idx_device_access_subject,priority:3;not null" json:"target_id"`
	TargetCode  string    `gorm:"size:64;index;not null" json:"target_code"`
	TargetName  string    `gorm:"size:128;not null" json:"target_name"`
	AccessLevel string    `gorm:"size:32;not null;default:view" json:"access_level"`
	DeviceIDs   string    `gorm:"type:text;not null" json:"device_ids"`
	DeviceNames string    `gorm:"type:text;not null" json:"device_names"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedBy   string    `gorm:"size:64" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
