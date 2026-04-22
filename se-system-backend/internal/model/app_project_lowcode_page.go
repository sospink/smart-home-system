package model

import "time"

// AppProjectLowcodePage 描述应用项目绑定的低代码页面存档。
type AppProjectLowcodePage struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ProjectID  uint       `gorm:"uniqueIndex;not null" json:"project_id"`
	Project    AppProject `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	TenantCode string     `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	SchemaJSON string     `gorm:"type:longtext;not null" json:"schema_json"`
	UpdatedBy  string     `gorm:"size:64;not null;default:系统管理员" json:"updated_by"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
