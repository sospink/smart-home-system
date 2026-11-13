package model

import "time"

// TelemetryPoint 描述设备数据采集后落库的时序数据点。
type TelemetryPoint struct {
	ID           uint      `gorm:"primaryKey"`
	DeviceID     uint      `gorm:"index;not null"`
	DeviceName   string    `gorm:"size:128;not null"`
	ProductKey   string    `gorm:"size:128;index;not null"`
	TenantCode   string    `gorm:"size:64;index;index:idx_telemetry_scope_reported,priority:1"`
	SourceType   string    `gorm:"size:64;index;index:idx_telemetry_scope_reported,priority:3;not null"`
	IsSample     bool      `gorm:"index;index:idx_telemetry_scope_reported,priority:2;not null;default:false"`
	MetricType   string    `gorm:"size:64;index;index:idx_telemetry_scope_reported,priority:4;not null"`
	NumericValue float64   `gorm:"type:decimal(16,4);default:0"`
	StringValue  string    `gorm:"size:255"`
	Unit         string    `gorm:"size:32"`
	PayloadJSON  string    `gorm:"type:text"`
	ReportedAt   time.Time `gorm:"index;index:idx_telemetry_scope_reported,priority:5;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
