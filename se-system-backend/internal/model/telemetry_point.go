package model

import "time"

// TelemetryPoint 描述设备数据采集后落库的时序数据点。
type TelemetryPoint struct {
	ID           uint      `gorm:"primaryKey"`
	DeviceID     uint      `gorm:"index;not null"`
	DeviceName   string    `gorm:"size:128;not null"`
	ProductKey   string    `gorm:"size:128;index;not null"`
	TenantCode   string    `gorm:"size:64;index"`
	SourceType   string    `gorm:"size:64;index;not null"`
	MetricType   string    `gorm:"size:64;index;not null"`
	NumericValue float64   `gorm:"type:decimal(16,4);default:0"`
	StringValue  string    `gorm:"size:255"`
	Unit         string    `gorm:"size:32"`
	PayloadJSON  string    `gorm:"type:text"`
	ReportedAt   time.Time `gorm:"index;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
