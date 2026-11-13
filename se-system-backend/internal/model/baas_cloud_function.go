package model

import "time"

// BaaSCloudFunction 描述云函数管理页使用的函数定义与最近执行结果。
type BaaSCloudFunction struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	TenantCode        string     `gorm:"size:64;index;uniqueIndex:uk_baas_function_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Name              string     `gorm:"size:128;not null" json:"name"`
	FunctionCode      string     `gorm:"size:64;uniqueIndex:uk_baas_function_tenant_code,priority:2;not null" json:"function_code"`
	Runtime           string     `gorm:"size:32;not null" json:"runtime"`
	Status            string     `gorm:"size:32;not null;default:active" json:"status"`
	TriggerType       string     `gorm:"size:32;not null;default:http" json:"trigger_type"`
	TimeoutSeconds    int        `gorm:"not null;default:10" json:"timeout_seconds"`
	EntryHandler      string     `gorm:"size:64;not null;default:handler" json:"entry_handler"`
	Description       string     `gorm:"size:255" json:"description"`
	SourceCode        string     `gorm:"type:longtext;not null" json:"source_code"`
	LastRunStatus     string     `gorm:"size:32;not null;default:idle" json:"last_run_status"`
	LastRunDurationMS int64      `gorm:"not null;default:0" json:"last_run_duration_ms"`
	LastRunLog        string     `gorm:"type:longtext" json:"last_run_log"`
	LastRunOutput     string     `gorm:"type:longtext" json:"last_run_output"`
	LastRunAt         *time.Time `json:"last_run_at"`
	CreatedBy         string     `gorm:"size:64;not null" json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
