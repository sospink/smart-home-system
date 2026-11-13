package model

import "time"

// AppProject 描述应用项目管理页使用的项目基础信息。
type AppProject struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	TenantCode      string     `gorm:"size:64;index;uniqueIndex:uk_app_project_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Name            string     `gorm:"size:128;not null" json:"name"`
	ProjectCode     string     `gorm:"size:64;uniqueIndex:uk_app_project_tenant_code,priority:2;not null" json:"project_code"`
	TargetType      string     `gorm:"size:16;not null;default:Web" json:"target_type"`
	Status          string     `gorm:"size:32;not null;default:draft" json:"status"`
	TemplateName    string     `gorm:"size:64" json:"template_name"`
	ModuleCount     int        `gorm:"not null;default:0" json:"module_count"`
	ComponentCount  int        `gorm:"not null;default:0" json:"component_count"`
	OwnerName       string     `gorm:"size:64;not null" json:"owner_name"`
	Description     string     `gorm:"size:255" json:"description"`
	EntryPath       string     `gorm:"size:128" json:"entry_path"`
	Domain          string     `gorm:"size:128" json:"domain"`
	LatestVersion   string     `gorm:"size:32;not null;default:v1.0.0" json:"latest_version"`
	LastPublishedAt *time.Time `json:"last_published_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
