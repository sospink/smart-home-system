package model

import "time"

// Role 描述系统角色定义。
type Role struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TenantCode      string    `gorm:"size:64;index;uniqueIndex:uk_role_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Code            string    `gorm:"size:64;uniqueIndex:uk_role_tenant_code,priority:2;not null" json:"code"`
	Name            string    `gorm:"size:64;not null" json:"name"`
	Description     string    `gorm:"size:255" json:"description"`
	PermissionCodes string    `gorm:"type:text" json:"permission_codes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
