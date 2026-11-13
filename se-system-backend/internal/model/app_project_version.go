package model

import "time"

// AppProjectVersion 描述应用版本控制页使用的版本快照信息。
type AppProjectVersion struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	TenantCode  string     `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	ProjectID   uint       `gorm:"not null;index;uniqueIndex:idx_project_version_code" json:"project_id"`
	Project     AppProject `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	VersionCode string     `gorm:"size:32;not null;uniqueIndex:idx_project_version_code" json:"version_code"`
	VersionName string     `gorm:"size:128;not null" json:"version_name"`
	ChangeLog   string     `gorm:"size:255" json:"change_log"`
	TriggerType string     `gorm:"size:32;not null;default:manual" json:"trigger_type"`
	CreatedBy   string     `gorm:"size:64;not null" json:"created_by"`
	Snapshot    string     `gorm:"type:longtext;not null" json:"snapshot"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
