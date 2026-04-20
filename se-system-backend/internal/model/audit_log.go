package model

import "time"

// AuditLog 描述关键操作审计日志，供审计留痕与后续验收页面使用。
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	Username   string    `gorm:"size:64;index" json:"username"`
	RoleCode   string    `gorm:"size:64;index" json:"role_code"`
	Action     string    `gorm:"size:64;index;not null" json:"action"`
	Resource   string    `gorm:"size:128;index;not null" json:"resource"`
	Method     string    `gorm:"size:16;not null" json:"method"`
	Path       string    `gorm:"size:255;not null" json:"path"`
	StatusCode int       `gorm:"not null" json:"status_code"`
	ClientIP   string    `gorm:"size:64" json:"client_ip"`
	UserAgent  string    `gorm:"size:255" json:"user_agent"`
	Detail     string    `gorm:"size:255" json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}
