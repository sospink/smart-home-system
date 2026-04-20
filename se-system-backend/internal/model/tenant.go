package model

import "time"

// Tenant 描述项目组工作空间与多租户基础信息。
type Tenant struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TenantCode    string    `gorm:"size:64;uniqueIndex;not null" json:"tenant_code"`
	Name          string    `gorm:"size:64;not null" json:"name"`
	WorkspaceName string    `gorm:"size:128;not null" json:"workspace_name"`
	Status        string    `gorm:"size:32;not null;default:active" json:"status"`
	OwnerName     string    `gorm:"size:64;not null" json:"owner_name"`
	MemberCount   int       `gorm:"not null;default:0" json:"member_count"`
	ProjectCount  int       `gorm:"not null;default:0" json:"project_count"`
	Description   string    `gorm:"size:255" json:"description"`
	IsCurrent     bool      `gorm:"not null;default:false" json:"is_current"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
