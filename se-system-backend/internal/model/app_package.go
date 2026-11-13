package model

import "time"

// AppPackage 描述应用打包页使用的打包记录信息。
type AppPackage struct {
	ID            uint               `gorm:"primaryKey" json:"id"`
	TenantCode    string             `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	ProjectID     uint               `gorm:"not null;index" json:"project_id"`
	Project       AppProject         `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	VersionID     *uint              `gorm:"index" json:"version_id"`
	Version       *AppProjectVersion `gorm:"constraint:OnDelete:SET NULL" json:"-"`
	PackageCode   string             `gorm:"size:64;not null;uniqueIndex" json:"package_code"`
	PackageName   string             `gorm:"size:128;not null" json:"package_name"`
	SourceVersion string             `gorm:"size:32;not null" json:"source_version"`
	TargetType    string             `gorm:"size:16;not null;default:H5" json:"target_type"`
	Status        string             `gorm:"size:32;not null;default:packing" json:"status"`
	ArtifactName  string             `gorm:"size:128;not null" json:"artifact_name"`
	ArtifactURL   string             `gorm:"size:255;not null" json:"artifact_url"`
	PreviewURL    string             `gorm:"size:255;not null" json:"preview_url"`
	QRContent     string             `gorm:"size:255;not null" json:"qr_content"`
	TriggerType   string             `gorm:"size:32;not null;default:manual" json:"trigger_type"`
	DownloadCount int                `gorm:"not null;default:0" json:"download_count"`
	CreatedBy     string             `gorm:"size:64;not null" json:"created_by"`
	Summary       string             `gorm:"size:255" json:"summary"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}
