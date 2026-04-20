package model

import "time"

// User 描述系统登录用户与基础身份信息。
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	DisplayName  string    `gorm:"size:64;not null" json:"display_name"`
	Email        string    `gorm:"size:128" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	RoleCode     string    `gorm:"size:64;index;not null" json:"role_code"`
	TenantCode   string    `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	Status       string    `gorm:"size:32;not null;default:active" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
