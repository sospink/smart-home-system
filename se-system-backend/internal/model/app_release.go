package model

import "time"

// AppRelease 描述应用发布页使用的发布记录信息。
type AppRelease struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	TenantCode    string      `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	ProjectID     uint        `gorm:"not null;index" json:"project_id"`
	Project       AppProject  `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	PackageID     *uint       `gorm:"index" json:"package_id"`
	Package       *AppPackage `gorm:"constraint:OnDelete:SET NULL" json:"-"`
	ReleaseCode   string      `gorm:"size:64;not null;uniqueIndex" json:"release_code"`
	ReleaseName   string      `gorm:"size:128;not null" json:"release_name"`
	PublishTarget string      `gorm:"size:32;not null;default:cloud" json:"publish_target"`
	Environment   string      `gorm:"size:64;not null" json:"environment"`
	Status        string      `gorm:"size:32;not null;default:publishing" json:"status"`
	SourceVersion string      `gorm:"size:32;not null" json:"source_version"`
	PackageName   string      `gorm:"size:128" json:"package_name"`
	AccessURL     string      `gorm:"size:255;not null" json:"access_url"`
	Domain        string      `gorm:"size:255;not null" json:"domain"`
	ShareURL      string      `gorm:"size:255;not null" json:"share_url"`
	PublishedBy   string      `gorm:"size:64;not null" json:"published_by"`
	Summary       string      `gorm:"size:255" json:"summary"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}
